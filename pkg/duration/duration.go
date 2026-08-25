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

	nano       int64 = 1e9
	MaxSeconds       = math.MaxInt64 / nano
)

const (
	unitSeconds = 1 << iota
	unitMinutes
	unitHours
	unitDays
)

type Duration struct {
	s int64
	d time.Duration
}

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

func (d *Duration) Duration() time.Duration {
	return d.d
}

func (d *Duration) Seconds() int64 {
	return d.s
}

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
