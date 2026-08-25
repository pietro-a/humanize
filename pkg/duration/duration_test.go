package duration_test

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/go-openapi/testify/v2/require"
	"github.com/pietro-a/humanize/pkg/duration"
)

const (
	min  = 60
	hour = 60 * min
	day  = 24 * hour

	nano int64 = 1e9
)

var durationTests = []struct {
	description string
	in          string
	want        int64
	err         error
}{
	{"empty duration", "", 0, duration.ErrInvalidDuration},
	{"unparsable string", "test", 0, duration.ErrInvalidDuration},
	{"negative number", "-1", 0, duration.ErrInvalidDuration},
	{"fractional duration", "3.14", 0, duration.ErrInvalidDuration},
	{"fractional human readable duration", "1.5s", 0, duration.ErrInvalidDuration},
	{"zero duration", "0", 0, nil},
	{"plain number", "3600", 3600 * nano, nil},
	{"minutes", "2m", 2 * min * nano, nil},
	{"minutes and seconds", "1m2s", (min + 2) * nano, nil},
	{"hours and minutes", "1h25m", (hour + 25*min) * nano, nil},
	{"days, hours and minutes", "1d25h3m", (day + 25*hour + 3*min) * nano, nil},
	{"mixed order", "5s25h3m1d", (5 + 25*hour + 3*min + day) * nano, nil},
	{"duration with unparsable parts", "5s-125htest3m1d", 0, duration.ErrInvalidDuration},
	{"unparsable parts with number", "test3600", 0, duration.ErrInvalidDuration},
	{"number with unparsable parts", "3600test", 0, duration.ErrInvalidDuration},
	{"maximum duration", fmt.Sprintf("%d", duration.MaxSeconds), duration.MaxSeconds * nano, nil},
	{"one second too big duration", fmt.Sprintf("%ds", duration.MaxSeconds+1), 0, duration.ErrDurationTooBig},
	{"duration too big", fmt.Sprintf("%dm", duration.MaxSeconds), 0, duration.ErrDurationTooBig},
	{"maximum human readable duration", "2562047h47m16s", duration.MaxSeconds * nano, nil},
	{"one second too big human readable duration", "2562047h47m17s", 0, duration.ErrDurationTooBig},
	{"fractional maximum duration", "2562047h47m16.854775807s", 0, duration.ErrInvalidDuration},
	{"repeated hours", "1h2m2h", 0, duration.ErrInvalidDuration},
	{"repeated minutes", "1m2s3m", 0, duration.ErrInvalidDuration},
	{"repeated seconds", "1s2m3s", 0, duration.ErrInvalidDuration},
	{"repeated days", "1d2h3d", 0, duration.ErrInvalidDuration},
	{"immediately repeated time unit", "1h2h", 0, duration.ErrInvalidDuration},
}

func TestNewDuration(t *testing.T) {
	for _, tt := range durationTests {
		t.Run(tt.description, func(t *testing.T) {
			res, err := duration.New(tt.in)
			switch tt.err {
			case nil:
				require.NoError(t, err)
				require.NotNil(t, res)
				require.Equal(t, tt.want, res.Duration().Nanoseconds())
				require.Equal(t, tt.want/nano, res.Seconds())
			default:
				require.Error(t, err)
				require.ErrorIs(t, err, tt.err)
			}
		})
	}
}

func TestDurationDecodeHook(t *testing.T) {
	res, err := duration.DurationDecodeHook(
		reflect.TypeFor[string](),
		reflect.TypeFor[duration.Duration](),
		"1h28m",
	)
	require.NoError(t, err)
	require.Equal(t, int64(5280), res.(*duration.Duration).Seconds())
}

func TestDurationDecodeHook_UnrelatedType(t *testing.T) {
	res, err := duration.DurationDecodeHook(
		reflect.TypeFor[int](),
		reflect.TypeFor[duration.Duration](),
		123,
	)
	require.NoError(t, err)
	require.Equal(t, 123, res)
}

func TestDurationDecodeHook_InvalidDuration(t *testing.T) {
	_, err := duration.DurationDecodeHook(
		reflect.TypeFor[string](),
		reflect.TypeFor[duration.Duration](),
		"invalid-size",
	)
	require.ErrorIs(t, err, duration.ErrInvalidDuration)
}
