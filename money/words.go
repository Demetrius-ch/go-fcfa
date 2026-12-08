package money

import "strings"

type Variant uint8

const (
	Standard Variant = iota
	Belgian
	Swiss
)

type Options struct {
	Currency   string
	Capitalize bool
	Variant    Variant
}

// ToWords converts n to French words using the default currency.
func ToWords(n int64) string {
	return ToWordsOpts(n, Options{})
}

// ToWordsOpts converts n to French words according to opts.
func ToWordsOpts(n int64, o Options) string {
	currency := o.Currency
	if currency == "" {
		currency = "franc CFA"
	}

	var text string
	if n < 0 {
		text = "moins " + uintWords(magnitude(n), o.Variant)
	} else {
		text = uintWords(uint64(n), o.Variant)
	}

	if n == 0 || n == 1 || n == -1 {
		text += " " + currency
	} else {
		text += " " + pluralCurrency(currency)
	}
	if o.Capitalize && text != "" {
		text = strings.ToUpper(text[:1]) + text[1:]
	}
	return text
}

func magnitude(n int64) uint64 {
	if n == 0 {
		return 0
	}
	return uint64(-(n + 1)) + 1
}

func pluralCurrency(currency string) string {
	if currency == "franc CFA" {
		return "francs CFA"
	}
	if currency == "franc" {
		return "francs"
	}
	if strings.HasPrefix(currency, "franc ") {
		return "francs " + strings.TrimPrefix(currency, "franc ")
	}
	return currency
}

func uintWords(n uint64, variant Variant) string {
	if n == 0 {
		return "zéro"
	}
	parts := make([]string, 0, 4)

	scales := []struct {
		value uint64
		name  string
	}{
		{1_000_000_000_000_000_000, "trillion"},
		{1_000_000_000_000_000, "billiard"},
		{1_000_000_000_000, "billion"},
		{1_000_000_000, "milliard"},
		{1_000_000, "million"},
		{1_000, "mille"},
	}
	for _, scale := range scales {
		if n >= scale.value {
			q := n / scale.value
			r := n % scale.value
			var prefix string
			if scale.value == 1_000 {
				prefix = under1000Words(q, variant)
				if prefix == "un" {
					prefix = ""
				}
				prefix = strings.Replace(prefix, " cents", " cent", 1)
				prefix = strings.Replace(prefix, "quatre-vingts", "quatre-vingt", 1)
			} else {
				prefix = under1000Words(q, variant)
			}
			name := scale.name
			if q > 1 && scale.value != 1_000 {
				name += "s"
			}
			if scale.value != 1_000 && r == 0 {
				parts = append(parts, strings.TrimSpace(prefix+" "+name)+" de")
			} else {
				parts = append(parts, strings.TrimSpace(prefix+" "+name))
			}
			n = r
		}
	}
	if n > 0 {
		parts = append(parts, under1000Words(n, variant))
	}
	return strings.Join(parts, " ")
}

func under1000Words(n uint64, variant Variant) string {
	if n == 0 {
		return ""
	}
	var words []string
	if n >= 100 {
		h := n / 100
		r := n % 100
		if h == 1 {
			words = append(words, "cent")
		} else {
			words = append(words, under20(h)+" cent")
		}
		if r == 0 && h > 1 {
			words[len(words)-1] += "s"
		}
		n = r
	}
	if n > 0 {
		words = append(words, under100Words(n, variant))
	}
	return strings.Join(words, " ")
}

func under100Words(n uint64, variant Variant) string {
	if n < 20 {
		return under20(n)
	}
	if n >= 70 && n < 80 {
		if variant == Swiss || variant == Belgian {
			r := n - 70
			return compoundVariant("septante", r)
		}
		r := n - 60
		if n == 70 {
			return "soixante-dix"
		}
		if n == 71 {
			return "soixante et onze"
		}
		return "soixante-" + under20(r)
	}
	if n >= 80 && n < 90 {
		r := n - 80
		if variant == Swiss {
			if r == 0 {
				return "huitante"
			}
			if r == 1 {
				return "huitante et un"
			}
			return "huitante-" + under20(r)
		}
		if r == 0 {
			return "quatre-vingts"
		}
		return "quatre-vingt-" + under20(r)
	}
	if n >= 90 {
		r := n - 90
		if variant == Standard {
			if r == 0 {
				return "quatre-vingt-dix"
			}
			if r == 1 {
				return "quatre-vingt-onze"
			}
			return "quatre-vingt-" + under20(r+10)
		}
		return compoundVariant("nonante", r)
	}

	var tens uint64
	var remainder uint64
	switch {
	case n < 70:
		tens = n / 10 * 10
		remainder = n % 10
	}

	base := tensName(tens)
	if remainder == 0 {
		return base
	}
	if remainder == 1 && (tens == 20 || tens == 30 || tens == 40 || tens == 50 || tens == 60) {
		return base + " et un"
	}
	return base + "-" + under20(remainder)
}

func compoundVariant(base string, remainder uint64) string {
	if remainder == 0 {
		return base
	}
	if remainder == 1 {
		return base + " et un"
	}
	return base + "-" + under20(remainder)
}

func under20(n uint64) string {
	names := []string{"zéro", "un", "deux", "trois", "quatre", "cinq", "six", "sept", "huit", "neuf", "dix", "onze", "douze", "treize", "quatorze", "quinze", "seize", "dix-sept", "dix-huit", "dix-neuf"}
	if n < uint64(len(names)) {
		return names[n]
	}
	return ""
}

func tensName(n uint64) string {
	names := map[uint64]string{
		20: "vingt", 30: "trente", 40: "quarante",
		50: "cinquante", 60: "soixante",
	}
	return names[n]
}
