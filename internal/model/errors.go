package model

import "errors"

// Domain errors shared across layers. They are returned by store/service and
// translated into HTTP status codes by the httpapi layer.
var (
	ErrNotFound        = errors.New("resource not found")
	ErrAlreadyExists   = errors.New("resource already exists")
	ErrInvalidArgument = errors.New("invalid argument")
	ErrConflict        = errors.New("concurrent edit conflict")
	ErrFrozen          = errors.New("resource is frozen and cannot be modified")
	ErrBadTransition   = errors.New("illegal state transition")
	ErrOutOfRange      = errors.New("frame index out of range")
	ErrStaleVersion    = errors.New("base version is stale")
	ErrUnknownSpeaker  = errors.New("unknown speaker")
	ErrFrameBackwards  = errors.New("frame order must not go backwards")
)

// IsNotFound reports whether err is (or wraps) ErrNotFound.
func IsNotFound(err error) bool {
	return errors.Is(err, ErrNotFound)
}
