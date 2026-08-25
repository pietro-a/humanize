package bytesize

import "errors"

var (
	ErrInvalidSize = errors.New("invalid size")
	ErrSizeTooBig  = errors.New("size too big")
)
