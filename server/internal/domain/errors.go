package domain

import "github.com/chessai/backend/pkg/apperror"

// Domain-level sentinel errors expressed as application errors so they map
// cleanly to HTTP responses at the transport layer.
var (
	ErrGameNotFound       = apperror.NotFound("game not found")
	ErrUserNotFound       = apperror.NotFound("user not found")
	ErrGameOver           = apperror.Conflict("game is already over")
	ErrNotYourTurn        = apperror.Conflict("it is not your turn to move")
	ErrIllegalMove        = apperror.Unprocessable("illegal move")
	ErrInvalidDifficulty  = apperror.BadRequest("invalid difficulty level")
	ErrInvalidColor       = apperror.BadRequest("invalid color")
	ErrEmailTaken         = apperror.Conflict("email is already registered")
	ErrInvalidCredentials = apperror.Unauthorized("invalid email or password")
	ErrEngineUnavailable  = apperror.Unavailable("chess engine is unavailable")
)
