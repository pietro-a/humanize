package bytesize_test

import (
	"fmt"
	"math"
	"reflect"
	"testing"

	"github.com/go-openapi/testify/v2/require"
	"github.com/pietro-a/humanize/pkg/bytesize"
)

var sizeTests = []struct {
	description string
	in          string
	want        int64
	err         error
}{
	{"empty size", "", 0, bytesize.ErrInvalidSize},
	{"zero size", "0", 0, nil},
	{"zero KiB", "0KiB", 0, nil},
	{"plain number", "3421", 3421, nil},
	{"bytes", "64B", 64 * bytesize.B, nil},
	{"SI kilobyte", "1kB", 1 * bytesize.KB, nil},
	{"JEDEC kilobyte", "2KB", 2 * bytesize.KiB, nil},
	{"IEC kibibyte", "3KiB", 3 * bytesize.KiB, nil},
	{"SI megabyte", "5MB", 5 * bytesize.MB, nil},
	{"IEC mebibyte", "9MiB", 9 * bytesize.MiB, nil},
	{"SI gigabyte", "10GB", 10 * bytesize.GB, nil},
	{"IEC gibibyte", "12GiB", 12 * bytesize.GiB, nil},
	{"SI terabyte", "14TB", 14 * bytesize.TB, nil},
	{"IEC tebibyte", "15TiB", 15 * bytesize.TiB, nil},
	{"plain string", "test", 0, bytesize.ErrInvalidSize},
	{"negative number", "-8192", 0, bytesize.ErrInvalidSize},
	{"fractional size", "3.14", 0, bytesize.ErrInvalidSize},
	{"size too big", fmt.Sprintf("%dKB", math.MaxInt64/10), 0, bytesize.ErrSizeTooBig},
	{"maximum KB", fmt.Sprintf("%dKB", math.MaxInt64/bytesize.KiB), (math.MaxInt64 / bytesize.KiB) * bytesize.KiB, nil},
	{"KB too big", fmt.Sprintf("%dKB", math.MaxInt64/bytesize.KiB+1), 0, bytesize.ErrSizeTooBig},
	{"MB too big", fmt.Sprintf("%dMB", math.MaxInt64/bytesize.MB+1), 0, bytesize.ErrSizeTooBig},
}

func TestNewSize(t *testing.T) {
	for _, tt := range sizeTests {
		t.Run(tt.description, func(t *testing.T) {
			res, err := bytesize.New(tt.in)
			switch tt.err {
			case nil:
				require.NoError(t, err)
				require.NotNil(t, res)
				require.Equal(t, tt.want, res.Bytes())
			default:
				require.Error(t, err)
				require.ErrorIs(t, err, tt.err)
			}
		})
	}
}

var stringTests = []struct {
	description string
	in          string
	wantIEC     string
	wantSI      string
}{
	{"plain number", "128", "128B", "128B"},
	{"bytes", "256B", "256B", "256B"},
	{"round kilobytes", "10000", "9.77KiB", "10KB"},
	{"round kibibytes", "10240", "10KiB", "10.24KB"},
	{"round megabytes", "2000000", "1.91MiB", "2MB"},
	{"round mebibytes", "2097152", "2MiB", "2.10MB"},
	{"kibibytes", "12345", "12.06KiB", "12.35KB"},
	{"mebibytes", "12345678", "11.77MiB", "12.35MB"},
	{"gibibytes", "123456789012", "114.98GiB", "123.46GB"},
	{"tebibytes", "123456789012345", "112.28TiB", "123.46TB"},
	{"big number", "1234567890123456789", "1122832.96TiB", "1234567.89TB"},
}

func TestString(t *testing.T) {
	for _, tt := range stringTests {
		t.Run(tt.description, func(t *testing.T) {
			res, err := bytesize.New(tt.in)
			require.NoError(t, err)
			require.NotNil(t, res)
			require.Equal(t, tt.wantIEC, res.IEC())
			require.Equal(t, tt.wantIEC, res.String())
			require.Equal(t, tt.wantSI, res.SI())
		})
	}
}

func TestByteSizeDecodeHook(t *testing.T) {
	res, err := bytesize.ByteSizeDecodeHook(
		reflect.TypeFor[string](),
		reflect.TypeFor[*bytesize.ByteSize](),
		"9MB",
	)
	require.NoError(t, err)
	require.Equal(t, int64(9000000), res.(*bytesize.ByteSize).Bytes())
}

func TestByteSizeDecodeHook_UnrelatedType(t *testing.T) {
	res, err := bytesize.ByteSizeDecodeHook(
		reflect.TypeFor[int](),
		reflect.TypeFor[bytesize.ByteSize](),
		123,
	)
	require.NoError(t, err)
	require.Equal(t, 123, res)
}

func TestByteSizeDecodeHook_InvalidSize(t *testing.T) {
	_, err := bytesize.ByteSizeDecodeHook(
		reflect.TypeFor[string](),
		reflect.TypeFor[bytesize.ByteSize](),
		"invalid-size",
	)
	require.ErrorIs(t, err, bytesize.ErrInvalidSize)
}
