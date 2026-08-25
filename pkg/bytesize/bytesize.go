package bytesize

import (
	"fmt"
	"math"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

const (
	B   int64 = 1
	KB  int64 = 1e3
	KiB int64 = 1 << 10
	MB  int64 = 1e6
	MiB int64 = 1 << 20
	GB  int64 = 1e9
	GiB int64 = 1 << 30
	TB  int64 = 1e12
	TiB int64 = 1 << 40
)

var (
	reByteSize = regexp.MustCompile(`^(\d+)(B|kB|KB|KiB|MB|MiB|GB|GiB|TB|TiB)?$`)
)

type ByteSize struct {
	b int64
}

func New(s string) (*ByteSize, error) {
	m := reByteSize.FindStringSubmatch(s)
	if m == nil {
		return nil, ErrInvalidSize
	}

	v, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		return nil, ErrInvalidSize
	}

	multiplier := B

	switch m[2] {
	case "B":
		multiplier = B
	case "kB":
		multiplier = KB
	case "KB", "KiB":
		multiplier = KiB
	case "MB":
		multiplier = MB
	case "MiB":
		multiplier = MiB
	case "GB":
		multiplier = GB
	case "GiB":
		multiplier = GiB
	case "TB":
		multiplier = TB
	case "TiB":
		multiplier = TiB
	}

	if v > math.MaxInt64/multiplier {
		return nil, ErrSizeTooBig
	}

	return &ByteSize{
		b: v * multiplier,
	}, nil
}

func (s *ByteSize) Bytes() int64 {
	return s.b
}

func (s *ByteSize) IEC() string {
	var (
		unit string
		size int64 = B
	)

	switch {
	case s.b > TiB:
		unit, size = "TiB", TiB
	case s.b/GiB > 0:
		unit, size = "GiB", GiB
	case s.b/MiB > 0:
		unit, size = "MiB", MiB
	case s.b/KiB > 0:
		unit, size = "KiB", KiB
	}

	if unit == "" {
		return fmt.Sprintf("%dB", s.b)
	}

	return strings.TrimSuffix(fmt.Sprintf("%.2f", float64(s.b)/float64(size)), ".00") + unit
}

func (s *ByteSize) SI() string {
	var (
		unit string
		size int64 = B
	)

	switch {
	case s.b > TB:
		unit, size = "TB", TB
	case s.b/GB > 0:
		unit, size = "GB", GB
	case s.b/MB > 0:
		unit, size = "MB", MB
	case s.b/KB > 0:
		unit, size = "KB", KB
	}

	if unit == "" {
		return fmt.Sprintf("%dB", s.b)
	}

	return strings.TrimSuffix(fmt.Sprintf("%.2f", float64(s.b)/float64(size)), ".00") + unit
}

func (s *ByteSize) String() string {
	return s.IEC()
}

func ByteSizeDecodeHook(from, to reflect.Type, data any) (any, error) {
	if from.Kind() != reflect.String {
		return data, nil
	}

	byteSizeType := reflect.TypeFor[ByteSize]()
	if to != byteSizeType && to != reflect.PointerTo(byteSizeType) {
		return data, nil
	}

	return New(data.(string))
}
