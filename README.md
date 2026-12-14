# go-fcfa

[![CI](https://github.com/Demetrius-ch/go-fcfa/actions/workflows/ci.yml/badge.svg)](https://github.com/Demetrius-ch/go-fcfa/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Demetrius-ch/go-fcfa.svg)](https://pkg.go.dev/github.com/Demetrius-ch/go-fcfa)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**FR :** Boîte à outils Go pour les montants FCFA, les numéros de téléphone et les factures en Afrique francophone.

**EN:** A Go toolkit for FCFA amounts, telephone numbers, and invoice sequences in French-speaking Africa.

![Animated go-fcfa terminal demo](docs/demo.gif)

## Installation

```sh
go get github.com/Demetrius-ch/go-fcfa
```

Requires Go 1.21 or newer. The module uses the standard library only.

## Money / Argent

### Amount in words / Montant en lettres

For `125,000 FCFA`, `money.ToWords(125000)` returns **cent vingt-cinq mille francs CFA**.

![125,000 FCFA written out in French with money.ToWords](docs/amount-in-words.png)

```go
fmt.Println(money.Format(1500000))
fmt.Println(money.ToWords(1250))
n, err := money.Parse("1 500 000 XAF")
```

## Phone / Téléphone

```go
n, err := phone.Parse("+236 75 12 34 56", "CF")
fmt.Println(n.E164)
fmt.Println(n.National)
fmt.Println(n.Operator)
```

## Invoice / Facture

```go
g, err := invoice.New("FAC-{YYYY}-{SEQ:5}", invoice.NewMemoryStore())
s, err := g.Next(context.Background(), "sales")
fmt.Println(s) // FAC-2026-00001
```

## Supported phone countries and operators / Pays et opérateurs mobiles

Phone parsing supports the country calling codes and national lengths below. Operator detection currently has verified prefixes only for the Central African Republic (CF); the other countries are parseable, but no operator prefix is registered yet.

| ISO | Calling code | National length | Verified operator prefixes currently detected |
|---|---:|---:|---|
| CF | +236 | 8 | 70: Moov RCA; 72: Orange; 75: Telecel |
| CM | +237 | 9 | Parsing supported; operator prefixes not registered |
| TD | +235 | 8 | Parsing supported; operator prefixes not registered |
| CG | +242 | 9 | Parsing supported; operator prefixes not registered |
| GA | +241 | 8 | Parsing supported; operator prefixes not registered |
| GQ | +240 | 9 | Parsing supported; operator prefixes not registered |
| CI | +225 | 10 | Parsing supported; operator prefixes not registered |
| SN | +221 | 9 | Parsing supported; operator prefixes not registered |
| ML | +223 | 8 | Parsing supported; operator prefixes not registered |
| BF | +226 | 8 | Parsing supported; operator prefixes not registered |
| BJ | +229 | 8 | Parsing supported; operator prefixes not registered |
| TG | +228 | 8 | Parsing supported; operator prefixes not registered |
| NE | +227 | 8 | Parsing supported; operator prefixes not registered |

Operator prefixes indicate the original operator, which may differ from the current one if number portability applies. Numbering plans change. See [CONTRIBUTING.md](CONTRIBUTING.md) to submit sourced and verified operator prefixes; unknown prefixes do not make an otherwise valid number invalid.

## Publish a version / Publier une version

Pour publier sur pkg.go.dev, pousse un tag de version sémantique. Utilise l’adresse e-mail vérifiée associée à ton compte GitHub pour que tes commits soient attribués à Demetrius-ch.

To publish on pkg.go.dev, push a semantic version tag. Use the verified email associated with your GitHub account so commits are attributed to Demetrius-ch.

```sh
git tag -a v0.1.0 -m "Release v0.1.0"
git push origin v0.1.0
```

Ensuite, ouvre [`github.com/Demetrius-ch/go-fcfa@v0.1.0`](https://pkg.go.dev/github.com/Demetrius-ch/go-fcfa@v0.1.0) ou demande le module via le proxy Go.

Then open the same pkg.go.dev page or request the module through the Go proxy:

```sh
GOPROXY=proxy.golang.org go list -m github.com/Demetrius-ch/go-fcfa@v0.1.0
```

For future releases, use a new tag (`v0.1.1`, `v0.2.0`, etc.); published tags should not be moved.

## Contributing / Contribution

See [CONTRIBUTING.md](CONTRIBUTING.md). Prefix submissions must include a citation to the national regulator or ITU plan.

## Roadmap

- Expand exact, sourced operator prefixes
- PostgreSQL/MySQL/Redis store adapters in examples
- Additional variants and currency labels
- More African country numbering plans
