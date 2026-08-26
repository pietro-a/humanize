// Package bytesize provides parsing and formatting of human-readable byte sizes.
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
	// B is the size of one byte.
	B int64 = 1
	// KB is the size of one kilobyte according to the SI convention.
	KB int64 = 1e3
	// KiB is the size of one kibibyte according to the IEC convention.
	KiB int64 = 1 << 10
	// MB is the size of one megabyte according to the SI convention.
	MB int64 = 1e6
	// MiB is the size of one mebibyte according to the IEC convention.
	MiB int64 = 1 << 20
	// GB is the size of one gigabyte according to the SI convention.
	GB int64 = 1e9
	// GiB is the size of one gibibyte according to the IEC convention.
	GiB int64 = 1 << 30
	// TB is the size of one terabyte according to the SI convention.
	TB int64 = 1e12
	// TiB is the size of one tebibyte according to the IEC convention.
	TiB int64 = 1 << 40
)

var (
	reByteSize = regexp.MustCompile(`^(\d+)(B|kB|KB|KiB|MB|MiB|GB|GiB|TB|TiB)?$`)
)

// ByteSize represents a size in bytes.
type ByteSize struct {
	b int64
}

// New parses a human-readable byte size.
//
// A number without a unit is interpreted as bytes.
// SI units use powers of 1000, while IEC units use powers of 1024.
// The JEDEC convention for kilobytes is also supported, where KB means
// 1024 bytes.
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

// Bytes returns the size in bytes.
func (s *ByteSize) Bytes() int64 {
	return s.b
}

// IEC returns the size formatted using IEC units.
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

// SI returns the size formatted using SI units.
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

// String returns the size formatted using IEC units.
func (s *ByteSize) String() string {
	return s.IEC()
}

// ByteSizeDecodeHook returns a mapstructure decode hook for converting
// string values to ByteSize or *ByteSize.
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
