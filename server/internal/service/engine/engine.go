// Package engine integrates the Stockfish chess engine over the UCI protocol.
// A single Engine wraps one Stockfish OS process; the Pool manages a bounded
// set of engines for safe concurrent use.
package engine

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ErrClosed is returned when an operation is attempted on a closed engine.
var ErrClosed = errors.New("engine: closed")

// Options configures a Stockfish process.
type Options struct {
	BinaryPath string
	Threads    int
	HashMB     int
}

// SearchRequest asks the engine to find the best move for a position.
type SearchRequest struct {
	// FEN is the position to analyze.
	FEN string
	// Depth limits search depth; 0 means unlimited (rely on MoveTime).
	Depth int
	// MoveTime caps the thinking time; 0 means rely on Depth.
	MoveTime time.Duration
	// SkillLevel maps to Stockfish "Skill Level" (0-20). -1 leaves it unset.
	SkillLevel int
}

// SearchResult is the engine's answer.
type SearchResult struct {
	// BestMove in UCI long algebraic notation (e.g. "e2e4", "e7e8q").
	BestMove string
	// Ponder is the expected reply, if provided.
	Ponder string
	// ScoreCP is the evaluation in centipawns from the side-to-move's view.
	ScoreCP int
	// MateIn is non-zero when a forced mate is detected (plies to mate).
	MateIn int
	// Depth reached.
	Depth int
}

// Engine is a handle to a single Stockfish process.
//
// A single long-lived goroutine reads the process's stdout and publishes every
// line on the `lines` channel. All consumers (handshake, isready, search) read
// from that one channel, which avoids the classic bug of spawning a fresh
// reader per call where concurrent readers steal each other's lines and the
// handshake deadlocks.
type Engine struct {
	cmd   *exec.Cmd
	stdin io.WriteCloser
	lines chan string // closed when the reader sees EOF

	mu     sync.Mutex
	closed bool
}

// New starts a Stockfish process and brings it to a ready state.
func New(ctx context.Context, opts Options) (*Engine, error) {
	if opts.BinaryPath == "" {
		opts.BinaryPath = "stockfish"
	}

	cmd := exec.Command(opts.BinaryPath)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, fmt.Errorf("engine: stdin pipe: %w", err)
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("engine: stdout pipe: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("engine: start %q: %w", opts.BinaryPath, err)
	}

	e := &Engine{
		cmd:   cmd,
		stdin: stdin,
		lines: make(chan string, 256),
	}
	go e.readLoop(stdout)

	// Bound the handshake so a missing or unresponsive binary fails fast at
	// startup rather than blocking indefinitely on a UCI reply.
	hsCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	if err := e.handshake(hsCtx, opts); err != nil {
		_ = e.Close()
		return nil, err
	}
	return e, nil
}

// readLoop is the single reader for the engine's stdout. It runs until the
// process exits (EOF), then closes `lines` so blocked consumers observe it.
func (e *Engine) readLoop(stdout io.Reader) {
	sc := bufio.NewScanner(stdout)
	// Allow long info lines (PVs) without "token too long" errors.
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		e.lines <- strings.TrimSpace(sc.Text())
	}
	close(e.lines)
}

// handshake performs the UCI initialization sequence and applies options.
func (e *Engine) handshake(ctx context.Context, opts Options) error {
	if err := e.send("uci"); err != nil {
		return err
	}
	if err := e.waitFor(ctx, "uciok"); err != nil {
		return fmt.Errorf("engine: handshake: %w", err)
	}

	if opts.Threads > 0 {
		_ = e.send(fmt.Sprintf("setoption name Threads value %d", opts.Threads))
	}
	if opts.HashMB > 0 {
		_ = e.send(fmt.Sprintf("setoption name Hash value %d", opts.HashMB))
	}

	return e.isReady(ctx)
}

// isReady issues "isready" and waits for "readyok".
func (e *Engine) isReady(ctx context.Context) error {
	if err := e.send("isready"); err != nil {
		return err
	}
	return e.waitFor(ctx, "readyok")
}

// BestMove analyzes a position and returns the engine's chosen move.
func (e *Engine) BestMove(ctx context.Context, req SearchRequest) (*SearchResult, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil, ErrClosed
	}

	// Configure strength (Skill Level). Lower values intentionally weaken play.
	if req.SkillLevel >= 0 {
		if err := e.send(fmt.Sprintf("setoption name Skill Level value %d", req.SkillLevel)); err != nil {
			return nil, err
		}
	}

	// Start from a clean transposition state for deterministic difficulty.
	if err := e.send("ucinewgame"); err != nil {
		return nil, err
	}
	if err := e.isReady(ctx); err != nil {
		return nil, err
	}

	if err := e.send("position fen " + req.FEN); err != nil {
		return nil, err
	}

	if err := e.send(buildGoCommand(req)); err != nil {
		return nil, err
	}

	return e.readBestMove(ctx)
}

func buildGoCommand(req SearchRequest) string {
	var b strings.Builder
	b.WriteString("go")
	if req.Depth > 0 {
		b.WriteString(" depth ")
		b.WriteString(strconv.Itoa(req.Depth))
	}
	if req.MoveTime > 0 {
		b.WriteString(" movetime ")
		b.WriteString(strconv.FormatInt(req.MoveTime.Milliseconds(), 10))
	}
	// Fallback so we never issue a bare "go" (infinite search).
	if req.Depth == 0 && req.MoveTime == 0 {
		b.WriteString(" movetime 1000")
	}
	return b.String()
}

// readBestMove consumes "info" lines until "bestmove" arrives.
func (e *Engine) readBestMove(ctx context.Context) (*SearchResult, error) {
	res := &SearchResult{}
	for {
		select {
		case <-ctx.Done():
			_ = e.send("stop")
			return nil, ctx.Err()
		case line, ok := <-e.lines:
			if !ok {
				return nil, ErrClosed
			}
			if strings.HasPrefix(line, "info ") {
				parseInfo(line, res)
				continue
			}
			if strings.HasPrefix(line, "bestmove") {
				parseBestMove(line, res)
				if res.BestMove == "" || res.BestMove == "(none)" {
					return nil, errors.New("engine: no legal move available")
				}
				return res, nil
			}
		}
	}
}

func parseBestMove(line string, res *SearchResult) {
	fields := strings.Fields(line)
	for i := 0; i < len(fields); i++ {
		switch fields[i] {
		case "bestmove":
			if i+1 < len(fields) {
				res.BestMove = fields[i+1]
			}
		case "ponder":
			if i+1 < len(fields) {
				res.Ponder = fields[i+1]
			}
		}
	}
}

func parseInfo(line string, res *SearchResult) {
	fields := strings.Fields(line)
	for i := 0; i < len(fields); i++ {
		switch fields[i] {
		case "depth":
			if i+1 < len(fields) {
				if d, err := strconv.Atoi(fields[i+1]); err == nil {
					res.Depth = d
				}
			}
		case "score":
			if i+2 < len(fields) {
				kind := fields[i+1]
				val, _ := strconv.Atoi(fields[i+2])
				if kind == "cp" {
					res.ScoreCP = val
					res.MateIn = 0
				} else if kind == "mate" {
					res.MateIn = val
				}
			}
		}
	}
}

// send writes a UCI command to the engine.
func (e *Engine) send(cmd string) error {
	if _, err := io.WriteString(e.stdin, cmd+"\n"); err != nil {
		return fmt.Errorf("engine: send %q: %w", cmd, err)
	}
	return nil
}

// waitFor consumes lines until one equals token or the context is cancelled.
func (e *Engine) waitFor(ctx context.Context, token string) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case line, ok := <-e.lines:
			if !ok {
				return ErrClosed
			}
			if line == token {
				return nil
			}
		}
	}
}

// Close terminates the engine process gracefully.
func (e *Engine) Close() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.closed {
		return nil
	}
	e.closed = true
	_ = e.send("quit")
	_ = e.stdin.Close()

	done := make(chan error, 1)
	go func() { done <- e.cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		_ = e.cmd.Process.Kill()
	}
	return nil
}
