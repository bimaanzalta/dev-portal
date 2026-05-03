package errors

import "errors"

var (
	ErrNotFound          = errors.New("resource not found")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
	ErrBadRequest        = errors.New("bad request")
	ErrConflict          = errors.New("conflict")
	ErrInternalServer    = errors.New("internal server error")
	ErrInvalidStatus     = errors.New("invalid status")
	ErrInvalidRole       = errors.New("invalid role")
	ErrUserPending       = errors.New("user is pending approval")
	ErrUserRejected      = errors.New("user has been rejected")
	ErrUserSuspended     = errors.New("user has been suspended")
	ErrDiscordFailed     = errors.New("discord notification failed")
	ErrInvalidTransition = errors.New("invalid status transition")
)
