package phone

import (
	"errors"
	"fmt"
	"testing"
)

func TestParseTable(t *testing.T) {
	tests := []struct {
		raw, country, e164, national, iso string
	}{
		{"+236 75 12 34 56", "CF", "+23675123456", "75123456", "CF"},
		{"00236 75123456", "CF", "+23675123456", "75123456", "CF"},
		{"75.12-34(56)", "CF", "+23675123456", "75123456", "CF"},
	}
	for _, tt := range tests {
		n, err := Parse(tt.raw, tt.country)
		if err != nil {
			t.Fatalf("Parse(%q): %v", tt.raw, err)
		}
		if n.E164 != tt.e164 || n.National != tt.national || n.CountryISO != tt.iso {
			t.Errorf("Parse(%q) = %+v", tt.raw, n)
		}
	}
}

func TestParseErrors(t *testing.T) {
	for _, raw := range []string{"", "call-me"} {
		if _, err := Parse(raw, "CF"); err == nil {
			t.Errorf("Parse(%q) unexpectedly succeeded", raw)
		}
	}
	if _, err := Parse("751234", "CF"); !errors.Is(err, ErrInvalidLength) {
		t.Errorf("length error = %v", err)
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
