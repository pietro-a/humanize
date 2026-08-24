package duration

import "errors"

var (
	ErrInvalidDuration = errors.New("invalid duration")
	ErrDurationTooBig  = errors.New("duration too big")
)
