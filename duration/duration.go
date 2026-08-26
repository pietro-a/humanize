// Package duration provides parsing of human-readable time durations.
package duration

import (
	"math"
	"reflect"
	"strconv"
	"time"
)

const (
	sec  int64 = 1
	min        = 60 * sec
	hour       = 60 * min
	day        = 24 * hour

	// MaxSeconds is the maximum number of seconds representable by time.Duration.
	MaxSeconds = math.MaxInt64 / int64(1e9)
)

const (
	unitSeconds = 1 << iota
	unitMinutes
	unitHours
	unitDays
)

// Duration represents a time duration specified in seconds.
type Duration struct {
	s int64
	d time.Duration
}

// New parses a human-readable duration.
//
// Supported units are seconds (s), minutes (m), hours (h), and days (d).
// A number without a unit is interpreted as seconds. Each unit may be
// specified at most once.
func New(s string) (*Duration, error) {
	if s == "" {
		return nil, ErrInvalidDuration
	}

	var res int64

	var units uint8
	for len(s) > 0 {
		i := 0
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}

		if i == 0 {
			return nil, ErrInvalidDuration
		}

		v, err := strconv.ParseInt(s[:i], 10, 64)
		if err != nil {
			return nil, ErrInvalidDuration
		}

		multiplier := sec

		if i < len(s) {
			switch s[i] {
			case 's':
				if units&unitSeconds != 0 {
					return nil, ErrInvalidDuration
				}
				units |= unitSeconds
				multiplier = sec
			case 'm':
				if units&unitMinutes != 0 {
					return nil, ErrInvalidDuration
				}
				units |= unitMinutes
				multiplier = min
			case 'h':
				if units&unitHours != 0 {
					return nil, ErrInvalidDuration
				}
				units |= unitHours
				multiplier = hour
			case 'd':
				if units&unitDays != 0 {
					return nil, ErrInvalidDuration
				}
				units |= unitDays
				multiplier = day
			default:
				return nil, ErrInvalidDuration
			}

			s = s[i+1:]
		} else {
			s = ""
		}

		if v > MaxSeconds/multiplier {
			return nil, ErrDurationTooBig
		}

		v *= multiplier

		if res > MaxSeconds-v {
			return nil, ErrDurationTooBig
		}

		res += v
	}

	return &Duration{
		s: res,
		d: time.Duration(res) * time.Second,
	}, nil
}

// Duration returns the value as a time.Duration.
func (d *Duration) Duration() time.Duration {
	return d.d
}

// Seconds returns the duration in seconds.
func (d *Duration) Seconds() int64 {
	return d.s
}

// DurationDecodeHook returns a mapstructure decode hook for converting
// string values to Duration or *Duration.
func DurationDecodeHook(from, to reflect.Type, data any) (any, error) {
	if from.Kind() != reflect.String {
		return data, nil
	}

	durationType := reflect.TypeFor[Duration]()
	if to != durationType && to != reflect.PointerTo(durationType) {
		return data, nil
	}

	return New(data.(string))
}
