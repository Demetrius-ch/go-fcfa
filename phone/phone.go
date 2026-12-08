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

type Country struct {
	ISO            string
	CountryCode    string
	NationalLength int
	Operators      map[string]string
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
	registerCountryLocked(Country{ISO: "CF", CountryCode: "+236", NationalLength: 8,
		Operators: map[string]string{"70": "TODO: verify", "75": "TODO: verify"}, Source: "ITU/T11; Central African Republic ARCEP"})
	registerCountryLocked(Country{ISO: "CM", CountryCode: "+237", NationalLength: 9,
		Operators: map[string]string{"650": "MTN", "651": "MTN", "652": "MTN", "653": "MTN", "654": "MTN",
			"655": "Orange", "656": "Orange", "657": "Orange", "658": "Orange", "659": "Orange",
			"680": "MTN", "681": "MTN", "682": "MTN", "683": "MTN", "690": "Orange", "691": "Orange",
			"692": "Orange", "693": "Orange", "694": "Orange"}, Source: "ITU/T11; Cameroon ART"})
	registerCountryLocked(Country{ISO: "TD", CountryCode: "+235", NationalLength: 8,
		Operators: map[string]string{"60": "Moov", "61": "Airtel", "66": "Moov", "77": "Airtel"},
		Source:    "ITU/T11; Chad ARCEP; TODO: verify"})
	registerCountryLocked(Country{ISO: "CG", CountryCode: "+242", NationalLength: 9,
		Operators: map[string]string{"06": "MTN", "04": "Airtel"}, Source: "ITU/T11; Congo ARPCE; TODO: verify"})
	registerCountryLocked(Country{ISO: "GA", CountryCode: "+241", NationalLength: 8,
		Operators: map[string]string{"60": "Airtel", "65": "Libertis", "66": "Moov"},
		Source:    "ITU/T11; Gabon ARCEP; TODO: verify"})
	registerCountryLocked(Country{ISO: "GQ", CountryCode: "+240", NationalLength: 9,
		Operators: map[string]string{}, Source: "ITU/T11; Equatorial Guinea numbering plan; TODO: verify"})
	registerCountryLocked(Country{ISO: "CI", CountryCode: "+225", NationalLength: 10,
		Operators: map[string]string{"07": "MTN", "05": "MTN", "01": "Orange"},
		Source:    "ITU/T11; Côte d'Ivoire ARTCI"})
	registerCountryLocked(Country{ISO: "SN", CountryCode: "+221", NationalLength: 9,
		Operators: map[string]string{"70": "Free", "76": "Free", "77": "Orange", "78": "Orange", "75": "Expresso"},
		Source:    "ITU/T11; Senegal ARTP"})
	registerCountryLocked(Country{ISO: "ML", CountryCode: "+223", NationalLength: 8,
		Operators: map[string]string{"66": "Orange", "67": "Orange", "74": "Malitel", "75": "Malitel", "76": "Telecel"},
		Source:    "ITU/T11; Mali AMRTP; TODO: verify"})
	registerCountryLocked(Country{ISO: "BF", CountryCode: "+226", NationalLength: 8,
		Operators: map[string]string{"50": "Telecel", "70": "Orange", "71": "Telecel", "72": "Telecel", "76": "Telecel", "78": "Orange"},
		Source:    "ITU/T11; Burkina Faso ARCEP; TODO: verify"})
	registerCountryLocked(Country{ISO: "BJ", CountryCode: "+229", NationalLength: 8,
		Operators: map[string]string{"01": "MTN", "40": "MTN", "50": "Moov", "60": "Moov", "90": "MTN", "91": "MTN", "97": "MTN"},
		Source:    "ITU/T11; Benin ARCEP; TODO: verify"})
	registerCountryLocked(Country{ISO: "TG", CountryCode: "+228", NationalLength: 8,
		Operators: map[string]string{"90": "Moov", "91": "Moov", "92": "Moov", "93": "Togo Cell", "99": "Togo Cell"},
		Source:    "ITU/T11; Togo ARCEP; TODO: verify"})
	registerCountryLocked(Country{ISO: "NE", CountryCode: "+227", NationalLength: 8,
		Operators: map[string]string{"90": "Orange", "91": "Orange", "92": "Orange", "93": "Moov", "96": "Moov", "98": "Airtel"},
		Source:    "ITU/T11; Niger ARCEP; TODO: verify"})
}

func registerCountryLocked(c Country) {
	c.ISO = strings.ToUpper(c.ISO)
	if c.NationalLength <= 0 {
		return
	}
	if c.CountryCode != "" && c.CountryCode[0] != '+' {
		c.CountryCode = "+" + c.CountryCode
	}
	countryMu.Lock()
	countries[c.ISO] = c
	countryMu.Unlock()
}

// RegisterCountry adds or replaces a country numbering plan.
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
	countryMu.RLock()
	defer countryMu.RUnlock()

	if strings.HasPrefix(raw, "+") {
		for iso, candidate := range countries {
			code := strings.TrimPrefix(candidate.CountryCode, "+")
			if strings.HasPrefix(digits, code) {
				if c.CountryCode == "" || len(code) > len(strings.TrimPrefix(c.CountryCode, "+")) {
					c, ok = candidate, true
					_ = iso
				}
			}
		}
	} else if strings.HasPrefix(digits, "00") {
		digits = digits[2:]
		for _, candidate := range countries {
			code := strings.TrimPrefix(candidate.CountryCode, "+")
			if strings.HasPrefix(digits, code) && (c.CountryCode == "" || len(code) > len(strings.TrimPrefix(c.CountryCode, "+"))) {
				c, ok = candidate, true
			}
		}
	} else {
		c, ok = countries[strings.ToUpper(strings.TrimSpace(defaultCountry))]
		if !ok {
			return Number{}, ErrUnknownCountry
		}
	}
	if !ok {
		return Number{}, ErrUnknownCountry
	}
	code := strings.TrimPrefix(c.CountryCode, "+")
	national := digits
	if strings.HasPrefix(digits, code) {
		national = digits[len(code):]
	}
	if len(national) != c.NationalLength {
		return Number{}, fmt.Errorf("%w: got %d digits, want %d", ErrInvalidLength, len(national), c.NationalLength)
	}
	op, _ := DetectOperator(c.CountryCode + national)
	return Number{
		E164: c.CountryCode + national, National: national,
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

// DetectOperator identifies an operator from the longest known prefix.
func DetectOperator(e164 string) (Operator, bool) {
	digits := strings.TrimPrefix(strings.TrimSpace(e164), "+")
	countryMu.RLock()
	defer countryMu.RUnlock()
	for _, c := range countries {
		code := strings.TrimPrefix(c.CountryCode, "+")
		if !strings.HasPrefix(digits, code) {
			continue
		}
		national := digits[len(code):]
		best := ""
		name := ""
		for prefix, operatorName := range c.Operators {
			if strings.HasPrefix(national, prefix) && len(prefix) > len(best) {
				best, name = prefix, operatorName
			}
		}
		if name != "" && !strings.Contains(name, "TODO") {
			return Operator{Name: name}, true
		}
	}
	return Operator{}, false
}

// Format renders n in E164, International, or National style.
func Format(n Number, style Style) string {
	switch style {
	case International:
		return n.CountryCode + " " + n.National
	case National:
		return n.National
	default:
		return n.E164
	}
}
