package phone

import "errors"

var (
	ErrEmpty          = errors.New("phone: empty number")
	ErrInvalidFormat  = errors.New("phone: invalid format")
	ErrUnknownCountry = errors.New("phone: unknown country")
	ErrInvalidLength  = errors.New("phone: invalid national length")
)
