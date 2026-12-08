// Package money formats and parses West and Central African CFA franc amounts.
package money

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// Format returns n using thin non-breaking spaces and the FCFA suffix.
func Format(n int64) string {
	if n == 0 {
		return "0 FCFA"
	}
	negative := n < 0
	var digits uint64
	if negative {
		digits = uint64(-(n + 1)) + 1
	} else {
		digits = uint64(n)
	}
	s := strconv.FormatUint(digits, 10)
	var b strings.Builder
	firstGroup := len(s) % 3
	if firstGroup == 0 {
		firstGroup = 3
	}
	if negative {
		b.WriteByte('-')
	}
	b.WriteString(s[:firstGroup])
	for i := firstGroup; i < len(s); i += 3 {
		b.WriteRune('\u202f')
		b.WriteString(s[i : i+3])
	}
	b.WriteString(" FCFA")
	return b.String()
}

// Parse parses a CFA franc amount. Decimal separators are rejected.
func Parse(s string) (int64, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrEmpty
	}

	upper := strings.ToUpper(s)
	for _, suffix := range []string{" FCFA", " XAF", " XOF", "F"} {
		if strings.HasSuffix(upper, suffix) {
			s = strings.TrimSpace(s[:len(s)-len(suffix)])
			break
		}
	}
	s = strings.TrimSpace(s)
	if s == "" {
		return 0, ErrEmpty
	}

	if strings.ContainsRune(s, ',') {
		return 0, ErrDecimal
	}
	if strings.ContainsRune(s, '.') {
		parts := strings.Split(s, ".")
		if len(parts) < 2 {
			return 0, ErrInvalidFormat
		}
		for i, part := range parts {
			if part == "" || (i == 0 && len(part) > 3) || (i > 0 && len(part) != 3) {
				return 0, ErrDecimal
			}
		}
		s = strings.ReplaceAll(s, ".", "")
	}

	negative := false
	if s[0] == '+' || s[0] == '-' {
		negative = s[0] == '-'
		s = strings.TrimSpace(s[1:])
	}
	s = strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		if r == ' ' || r == '\u00a0' || r == '\u202f' || r == '.' {
			return -1
		}
		return r
	}, s)
	if s == "" {
		return 0, ErrInvalidFormat
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("%w: %q", ErrInvalidFormat, s)
		}
	}

	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrInvalidFormat, err)
	}
	if negative {
		if n > uint64(math.MaxInt64)+1 {
			return 0, fmt.Errorf("%w: out of int64 range", ErrInvalidFormat)
		}
		if n == uint64(math.MaxInt64)+1 {
			return math.MinInt64, nil
		}
		return -int64(n), nil
	}
	if n > math.MaxInt64 {
		return 0, fmt.Errorf("%w: out of int64 range", ErrInvalidFormat)
	}
	return int64(n), nil
}
