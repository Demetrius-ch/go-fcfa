package money

import (
	"errors"
	"fmt"
	"math"
	"testing"
)

func TestFormat(t *testing.T) {
	tests := []struct {
		n    int64
		want string
	}{
		{0, "0 FCFA"}, {1500000, "1\u202f500\u202f000 FCFA"},
		{-1500, "-1\u202f500 FCFA"}, {math.MinInt64, "-9\u202f223\u202f372\u202f036\u202f854\u202f775\u202f808 FCFA"},
	}
	for _, tt := range tests {
		if got := Format(tt.n); got != tt.want {
			t.Errorf("Format(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestParse(t *testing.T) {
	tests := []struct {
		s    string
		want int64
	}{
		{"1 500 000", 1500000}, {"1500000", 1500000},
		{"1.500.000", 1500000}, {"1 500 000 FCFA", 1500000},
		{"1500000F", 1500000}, {"1 500 000 XAF", 1500000},
	}
	for _, tt := range tests {
		got, err := Parse(tt.s)
		if err != nil || got != tt.want {
			t.Errorf("Parse(%q) = %d, %v; want %d", tt.s, got, err, tt.want)
		}
	}
	if _, err := Parse("1.5"); !errors.Is(err, ErrDecimal) {
		t.Errorf("Parse decimal error = %v, want ErrDecimal", err)
	}
}

func TestToWords(t *testing.T) {
	tests := []struct {
		n    int64
		want string
	}{
		{0, "zéro franc CFA"}, {1, "un franc CFA"},
		{1250, "mille deux cent cinquante francs CFA"},
		{2500000, "deux millions cinq cent mille francs CFA"},
		{1000000, "un million de francs CFA"},
		{70, "soixante-dix francs CFA"}, {71, "soixante et onze francs CFA"},
		{80, "quatre-vingts francs CFA"}, {81, "quatre-vingt-un francs CFA"},
		{90, "quatre-vingt-dix francs CFA"},
		{200000, "deux cent mille francs CFA"},
		{80000, "quatre-vingt mille francs CFA"},
	}
	for _, tt := range tests {
		if got := ToWords(tt.n); got != tt.want {
			t.Errorf("ToWords(%d) = %q, want %q", tt.n, got, tt.want)
		}
	}
}

func TestToWordsVariants(t *testing.T) {
	if got := ToWordsOpts(71, Options{Variant: Belgian}); got != "septante et un francs CFA" {
		t.Errorf("Belgian 71 = %q", got)
	}
	if got := ToWordsOpts(80, Options{Variant: Swiss}); got != "huitante francs CFA" {
		t.Errorf("Swiss 80 = %q", got)
	}
}

func ExampleFormat() {
	fmt.Println(Format(1500000))
	// Output: 1 500 000 FCFA
}

func BenchmarkFormat(b *testing.B) {
	for i := 0; i < b.N; i++ {
		Format(1500000)
	}
}
