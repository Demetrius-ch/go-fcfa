// Package phone validates and normalizes African telephone numbers.
package phone

import (
	"fmt"
	"strings"
	"sync"
	"unicode"
)

type Style uint8

const (
	E164 Style = iota
	International
	National
)

type Number struct {
	E164        string
	National    string
	CountryISO  string
	CountryCode string
	Operator    string
	Valid       bool
}

type Operator struct {
	Name string
}

const (
	Orange  = "Orange"
	Telecel = "Telecel"
	MTN     = "MTN"
	Moov    = "Moov"
	MoovRCA = "Moov RCA"
	Airtel  = "Airtel"
	Free    = "Free"
)

type OperatorPrefix struct {
	Prefix   string
	Operator string
}

type Country struct {
	ISO            string
	CountryCode    string
	NationalLength int
	Grouping       []int
	TrunkPrefix    string
	Operators      []OperatorPrefix
	Source         string
}

var (
	countryMu sync.RWMutex
	countries = map[string]Country{}
)

func init() {
	// Source: national regulators and ITU numbering plans. Prefixes marked in
	// comments as TODO require verification against a current operator allocation.
	registerBuiltins()
}

func registerBuiltins() {
	registerCountryLocked(Country{
		ISO: "CF", CountryCode: "236", NationalLength: 8, Grouping: []int{2, 2, 2, 2},
		Operators: []OperatorPrefix{
			{Prefix: "72", Operator: Orange},
			{Prefix: "75", Operator: Telecel},
			{Prefix: "70", Operator: MoovRCA},
		},
		Source: "ARCEP Centrafrique; prefix allocations confirmed 2026-12-11",
	})
	registerCountryLocked(Country{ISO: "CM", CountryCode: "237", NationalLength: 9, Grouping: []int{3, 3, 3}, Source: "Source: Cameroon ART; TODO: verify grouping and operator prefixes"})
	registerCountryLocked(Country{ISO: "TD", CountryCode: "235", NationalLength: 8, Grouping: []int{2, 2, 2, 2}, Source: "Source: Chad ARCEP; TODO: verify grouping and operator prefixes"})
	registerCountryLocked(Country{ISO: "CG", CountryCode: "242", NationalLength: 9, Grouping: []int{3, 3, 3}, Source: "Source: Congo ARPCE; TODO: verify grouping and operator prefixes"})
	registerCountryLocked(Country{ISO: "GA", CountryCode: "241", NationalLength: 8, Grouping: []int{2, 2, 2, 2}, Source: "Source: Gabon ARCEP; TODO: verify grouping and operator prefixes"})
	registerCountryLocked(Country{ISO: "GQ", CountryCode: "240", NationalLength: 9, Grouping: []int{3, 3, 3}, Source: "Source: Equatorial Guinea regulator; TODO: verify grouping and operator prefixes"})
	registerCountryLocked(Country{ISO: "CI", CountryCode: "225", NationalLength: 10, Grouping: []int{2, 2, 2, 2, 2}, Source: "Source: Côte d'Ivoire ARTCI; TODO: verify grouping and operator prefixes"})
	registerCountryLocked(Country{ISO: "SN", CountryCode: "221", NationalLength: 9, Grouping: []int{3, 3, 3}, Source: "Source: Senegal ARTP; TODO: verify grouping and operator prefixes"})
	registerCountryLocked(Country{ISO: "ML", CountryCode: "223", NationalLength: 8, Grouping: []int{2, 2, 2, 2}, Source: "Source: Mali AMRTP; TODO: verify grouping and operator prefixes"})
	registerCountryLocked(Country{ISO: "BF", CountryCode: "226", NationalLength: 8, Grouping: []int{2, 2, 2, 2}, Source: "Source: Burkina Faso ARCEP; TODO: verify grouping and operator prefixes"})
	registerCountryLocked(Country{ISO: "BJ", CountryCode: "229", NationalLength: 8, Grouping: []int{2, 2, 2, 2}, Source: "Source: Benin ARCEP; TODO: verify grouping and operator prefixes"})
	registerCountryLocked(Country{ISO: "TG", CountryCode: "228", NationalLength: 8, Grouping: []int{2, 2, 2, 2}, Source: "Source: Togo ARCEP; TODO: verify grouping and operator prefixes"})
	registerCountryLocked(Country{ISO: "NE", CountryCode: "227", NationalLength: 8, Grouping: []int{2, 2, 2, 2}, Source: "Source: Niger ARCEP; TODO: verify grouping and operator prefixes"})
}

func registerCountryLocked(c Country) {
	c.ISO = strings.ToUpper(c.ISO)
	c.CountryCode = strings.TrimPrefix(c.CountryCode, "+")
	if c.ISO == "" || c.CountryCode == "" {
		return
	}
	c.Grouping = append([]int(nil), c.Grouping...)
	c.Operators = append([]OperatorPrefix(nil), c.Operators...)
	countryMu.Lock()
	defer countryMu.Unlock()
	if previous, exists := countries[c.ISO]; exists {
		if c.NationalLength <= 0 {
			c.NationalLength = previous.NationalLength
		}
		if len(c.Grouping) == 0 {
			c.Grouping = append([]int(nil), previous.Grouping...)
		}
		if c.TrunkPrefix == "" {
			c.TrunkPrefix = previous.TrunkPrefix
		}
		if c.Source == "" {
			c.Source = previous.Source
		}
		merged := append([]OperatorPrefix(nil), previous.Operators...)
		for _, added := range c.Operators {
			replaced := false
			for i := range merged {
				if merged[i].Prefix == added.Prefix {
					merged[i] = added
					replaced = true
					break
				}
			}
			if !replaced {
				merged = append(merged, added)
			}
		}
		c.Operators = merged
	} else if c.NationalLength <= 0 {
		return
	}
	countries[c.ISO] = c
}

// RegisterCountry adds a country numbering plan or merges its operator
// prefixes into an existing plan. A matching prefix replaces its old operator.
// The country code is stored without a leading plus, grouping contains national
// digit group sizes, and operator prefixes are matched against national digits.
func RegisterCountry(c Country) {
	registerCountryLocked(c)
}

func clean(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrEmpty
	}
	var b strings.Builder
	for _, r := range raw {
		if unicode.IsDigit(r) {
			if r >= '0' && r <= '9' {
				b.WriteRune(r)
			} else {
				return "", ErrInvalidFormat
			}
		} else if r == '+' || r == ' ' || r == '\u00a0' || r == '\u202f' || r == '-' || r == '.' || r == '(' || r == ')' {
			continue
		} else {
			return "", ErrInvalidFormat
		}
	}
	if b.Len() == 0 {
		return "", ErrInvalidFormat
	}
	return b.String(), nil
}

// Parse validates raw and returns a normalized Number.
func Parse(raw, defaultCountry string) (Number, error) {
	raw = strings.TrimSpace(raw)
	digits, err := clean(raw)
	if err != nil {
		return Number{}, err
	}

	var c Country
	var ok bool
	international := strings.HasPrefix(raw, "+")
	if strings.HasPrefix(digits, "00") {
		digits = digits[2:]
		international = true
	}

	countryMu.RLock()
	defer countryMu.RUnlock()

	if international {
		c, ok = findCountryByCode(digits)
		if ok {
			digits = digits[len(c.CountryCode):]
		}
	} else {
		c, ok = countries[strings.ToUpper(strings.TrimSpace(defaultCountry))]
		if !ok {
			return Number{}, ErrUnknownCountry
		}
		if len(digits) == c.NationalLength+len(c.CountryCode) && strings.HasPrefix(digits, c.CountryCode) {
			digits = digits[len(c.CountryCode):]
		}
	}
	if !ok {
		return Number{}, ErrUnknownCountry
	}
	if len(digits) != c.NationalLength {
		return Number{}, fmt.Errorf("%w: got %d digits, want %d", ErrInvalidLength, len(digits), c.NationalLength)
	}
	op, _ := findOperator(c, digits)
	national := formatNational(c, digits)
	return Number{
		E164: "+" + c.CountryCode + digits, National: national,
		CountryISO: c.ISO, CountryCode: c.CountryCode,
		Operator: op.Name, Valid: true,
	}, nil
}

// Normalize returns the E.164 representation of raw.
func Normalize(raw, defaultCountry string) (string, error) {
	n, err := Parse(raw, defaultCountry)
	if err != nil {
		return "", err
	}
	return n.E164, nil
}

// IsValid reports whether raw is a valid number for defaultCountry.
func IsValid(raw, defaultCountry string) bool {
	n, err := Parse(raw, defaultCountry)
	return err == nil && n.Valid
}

// DetectOperator identifies the original operator from the longest matching
// national-number prefix. Portability may mean the current operator differs.
func DetectOperator(e164 string) (Operator, bool) {
	e164 = strings.TrimSpace(e164)
	if !strings.HasPrefix(e164, "+") {
		return Operator{}, false
	}
	digits, err := clean(e164)
	if err != nil {
		return Operator{}, false
	}
	countryMu.RLock()
	defer countryMu.RUnlock()
	c, ok := findCountryByCode(digits)
	if !ok {
		return Operator{}, false
	}
	national := digits[len(c.CountryCode):]
	return findOperator(c, national)
}

// Format renders n in E164, International, or National style.
func Format(n Number, style Style) string {
	switch style {
	case International:
		return "+" + n.CountryCode + " " + n.National
	case National:
		return n.National
	default:
		return n.E164
	}
}

func findCountryByCode(digits string) (Country, bool) {
	var best Country
	for _, c := range countries {
		if strings.HasPrefix(digits, c.CountryCode) && len(c.CountryCode) > len(best.CountryCode) {
			best = c
		}
	}
	return best, best.ISO != ""
}

func findOperator(c Country, national string) (Operator, bool) {
	bestPrefix := ""
	bestOperator := ""
	for _, prefix := range c.Operators {
		if prefix.Prefix != "" && strings.HasPrefix(national, prefix.Prefix) && len(prefix.Prefix) > len(bestPrefix) {
			bestPrefix = prefix.Prefix
			bestOperator = prefix.Operator
		}
	}
	if bestOperator == "" {
		return Operator{}, false
	}
	return Operator{Name: bestOperator}, true
}

func formatNational(c Country, digits string) string {
	var groups []string
	for _, size := range c.Grouping {
		if len(digits) == 0 {
			break
		}
		if size <= 0 || size > len(digits) {
			groups = append(groups, digits)
			digits = ""
			break
		}
		groups = append(groups, digits[:size])
		digits = digits[size:]
	}
	if digits != "" {
		groups = append(groups, digits)
	}
	formatted := strings.Join(groups, " ")
	if c.TrunkPrefix != "" {
		return c.TrunkPrefix + " " + formatted
	}
	return formatted
}
