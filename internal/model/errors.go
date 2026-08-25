package model

import "errors"

var (
	ErrNotFound      = errors.New("resource not found")
	ErrConflict      = errors.New("resource conflict")
	ErrInvalid       = errors.New("invalid module description")
	ErrDuplicate     = errors.New("duplicate resource")
	ErrBadTransition = errors.New("illegal state transition")
	ErrSealed        = errors.New("module is sealed")
	ErrPolicyMissing = errors.New("active policy missing")
	ErrAnalysisBusy  = errors.New("analysis already running")
	ErrUnknownTarget = errors.New("call edge target is unknown")
	ErrEmptyEntry    = errors.New("module has no exported entry")
)
