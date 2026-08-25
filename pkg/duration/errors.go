package duration

import "errors"

var (
	// ErrInvalidDuration is returned when a duration cannot be parsed.
	ErrInvalidDuration = errors.New("invalid duration")
	// ErrDurationTooBig is returned when a duration cannot be represented by time.Duration.
	ErrDurationTooBig = errors.New("duration too big")
)
