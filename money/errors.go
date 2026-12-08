package money

import "errors"

var (
	ErrEmpty         = errors.New("money: empty amount")
	ErrInvalidFormat = errors.New("money: invalid format")
	ErrDecimal       = errors.New("money: decimal amounts are not supported")
)
