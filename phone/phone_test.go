package phone

import (
	"errors"
	"fmt"
	"testing"
)

func TestParseCentralAfricanRepublicVariants(t *testing.T) {
	tests := []struct {
		name string
		raw  string
	}{
		{name: "national", raw: "75 12 34 56"},
		{name: "international plus", raw: "+236 75 12 34 56"},
		{name: "international prefix", raw: "0023675123456"},
		{name: "parenthesized calling code", raw: "(236) 75-12-34-56"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n, err := Parse(tt.raw, "CF")
			if err != nil {
				t.Fatalf("Parse(%q): %v", tt.raw, err)
			}
			if n.E164 != "+23675123456" {
				t.Errorf("E164 = %q, want %q", n.E164, "+23675123456")
			}
			if n.National != "75 12 34 56" {
				t.Errorf("National = %q, want %q", n.National, "75 12 34 56")
			}
			if n.CountryISO != "CF" {
				t.Errorf("CountryISO = %q, want CF", n.CountryISO)
			}
			if n.CountryCode != "236" {
				t.Errorf("CountryCode = %q, want 236", n.CountryCode)
			}
			if n.Operator != Telecel {
				t.Errorf("Operator = %q, want %q", n.Operator, Telecel)
			}
			if !n.Valid {
				t.Error("Valid = false, want true")
			}
			if n.National == n.E164 || n.National == "" || n.National[0] == '+' {
				t.Errorf("National must be grouped national digits without calling code: %+v", n)
			}
			if got := Format(n, E164); got != "+23675123456" {
				t.Errorf("Format(E164) = %q", got)
			}
			if got := Format(n, International); got != "+236 75 12 34 56" {
				t.Errorf("Format(International) = %q", got)
			}
			if got := Format(n, National); got != "75 12 34 56" {
				t.Errorf("Format(National) = %q", got)
			}
		})
	}
}

func TestParseCentralAfricanRepublicOperators(t *testing.T) {
	tests := []struct {
		raw      string
		operator string
	}{
		{raw: "72 12 34 56", operator: Orange},
		{raw: "75 12 34 56", operator: Telecel},
		{raw: "70 12 34 56", operator: MoovRCA},
	}
	for _, tt := range tests {
		n, err := Parse(tt.raw, "CF")
		if err != nil {
			t.Fatalf("Parse(%q): %v", tt.raw, err)
		}
		if n.Operator != tt.operator {
			t.Errorf("Parse(%q).Operator = %q, want %q", tt.raw, n.Operator, tt.operator)
		}
	}
}

func TestUnknownOperatorDoesNotInvalidateNumber(t *testing.T) {
	n, err := Parse("99 12 34 56", "CF")
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if !n.Valid || n.Operator != "" {
		t.Errorf("Parse returned %+v, want valid number with unknown operator", n)
	}
	if operator, ok := DetectOperator(n.E164); ok || operator.Name != "" {
		t.Errorf("DetectOperator(%q) = %+v, %t; want unknown", n.E164, operator, ok)
	}
}

func TestDetectOperatorUsesLongestNationalPrefix(t *testing.T) {
	country := Country{
		Operators: []OperatorPrefix{
			{Prefix: "75", Operator: Telecel},
			{Prefix: "750", Operator: Orange},
		},
	}
	operator, ok := findOperator(country, "75012345")
	if !ok || operator.Name != Orange {
		t.Errorf("findOperator = %+v, %t; want Orange", operator, ok)
	}
}

func TestRegisterCountryMergesAndOverridesPrefixes(t *testing.T) {
	RegisterCountry(Country{
		ISO: "ZZ", CountryCode: "999", NationalLength: 6, Grouping: []int{3, 3},
		Operators: []OperatorPrefix{{Prefix: "12", Operator: Orange}},
	})
	RegisterCountry(Country{
		ISO: "ZZ", CountryCode: "+999",
		Operators: []OperatorPrefix{
			{Prefix: "12", Operator: Telecel},
			{Prefix: "34", Operator: Moov},
		},
	})

	tests := []struct {
		raw      string
		operator string
	}{
		{raw: "12 34 56", operator: Telecel},
		{raw: "34 12 56", operator: Moov},
	}
	for _, tt := range tests {
		n, err := Parse(tt.raw, "ZZ")
		if err != nil {
			t.Fatalf("Parse(%q): %v", tt.raw, err)
		}
		if n.Operator != tt.operator {
			t.Errorf("Parse(%q).Operator = %q, want %q", tt.raw, n.Operator, tt.operator)
		}
	}
}

func TestParseInvalidLengths(t *testing.T) {
	for _, raw := range []string{"75 12 34 5", "75 12 34 567"} {
		if _, err := Parse(raw, "CF"); !errors.Is(err, ErrInvalidLength) {
			t.Errorf("Parse(%q) error = %v, want ErrInvalidLength", raw, err)
		}
	}
}

func TestParseErrors(t *testing.T) {
	for _, raw := range []string{"", "call-me"} {
		if _, err := Parse(raw, "CF"); err == nil {
			t.Errorf("Parse(%q) unexpectedly succeeded", raw)
		}
	}
	if _, err := Parse("75123456", "XX"); !errors.Is(err, ErrUnknownCountry) {
		t.Errorf("country error = %v", err)
	}
}

func ExampleNormalize() {
	s, _ := Normalize("+236 75 12 34 56", "")
	fmt.Println(s)
	// Output: +23675123456
}

func FuzzParse(f *testing.F) {
	f.Add("+236 75 12 34 56", "CF")
	f.Add("0023675123456", "CF")
	f.Add("(236) 75-12-34-56", "CF")
	f.Add("abc", "CF")
	f.Fuzz(func(t *testing.T, raw, country string) {
		n, err := Parse(raw, country)
		if err == nil && (!n.Valid || n.E164 == "") {
			t.Fatal("successful parse returned invalid Number")
		}
	})
}

func BenchmarkParse(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_, _ = Parse("+236 75 12 34 56", "CF")
	}
}
