package invoice

import "errors"

var (
	ErrInvalidFormat = errors.New("invoice: invalid format")
	ErrInvalidScope  = errors.New("invoice: empty key")
	ErrStore         = errors.New("invoice: store error")
)
