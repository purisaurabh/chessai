package engine

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Pool manages a bounded set of Stockfish engines for concurrent use. Engines
// are checked out for the duration of a search and returned afterwards. A
// broken engine is transparently replaced.
type Pool struct {
	opts        Options
	moveTimeout time.Duration

	free   chan *Engine
	mu     sync.Mutex
	closed bool
	size   int
}

// NewPool starts `size` engines and returns a ready pool.
func NewPool(ctx context.Context, size int, moveTimeout time.Duration, opts Options) (*Pool, error) {
	if size < 1 {
		size = 1
	}
	p := &Pool{
		opts:        opts,
		moveTimeout: moveTimeout,
		free:        make(chan *Engine, size),
		size:        size,
	}
	for i := 0; i < size; i++ {
		e, err := New(ctx, opts)
		if err != nil {
			p.Close()
			return nil, fmt.Errorf("engine pool: warm-up %d/%d: %w", i+1, size, err)
		}
		p.free <- e
	}
	return p, nil
}

// BestMove checks out an engine, runs the search and returns it to the pool.
func (p *Pool) BestMove(ctx context.Context, req SearchRequest) (*SearchResult, error) {
	eng, err := p.acquire(ctx)
	if err != nil {
		return nil, err
	}

	// Bound the search by the configured move timeout to protect the pool.
	searchCtx := ctx
	if p.moveTimeout > 0 {
		var cancel context.CancelFunc
		searchCtx, cancel = context.WithTimeout(ctx, p.moveTimeout+req.MoveTime)
		defer cancel()
	}

	res, err := eng.BestMove(searchCtx, req)
	if err != nil {
		// Engine likely unhealthy: drop it and spin up a replacement.
		_ = eng.Close()
		p.replace()
		return nil, err
	}

	p.release(eng)
	return res, nil
}

func (p *Pool) acquire(ctx context.Context) (*Engine, error) {
	select {
	case e := <-p.free:
		return e, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

func (p *Pool) release(e *Engine) {
	p.mu.Lock()
	closed := p.closed
	p.mu.Unlock()
	if closed {
		_ = e.Close()
		return
	}
	p.free <- e
}

// replace asynchronously starts a fresh engine to keep the pool at capacity.
func (p *Pool) replace() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		e, err := New(ctx, p.opts)
		if err != nil {
			return
		}
		p.release(e)
	}()
}

// Close shuts down all engines in the pool.
func (p *Pool) Close() {
	p.mu.Lock()
	if p.closed {
		p.mu.Unlock()
		return
	}
	p.closed = true
	p.mu.Unlock()

	for {
		select {
		case e := <-p.free:
			_ = e.Close()
		default:
			return
		}
	}
}
