# go-fcfa

[![CI](https://github.com/Demetrius-ch/go-fcfa/actions/workflows/ci.yml/badge.svg)](https://github.com/Demetrius-ch/go-fcfa/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/Demetrius-ch/go-fcfa.svg)](https://pkg.go.dev/github.com/Demetrius-ch/go-fcfa)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

**FR :** Boîte à outils Go pour les montants FCFA, les numéros de téléphone et les factures en Afrique francophone.

**EN:** A Go toolkit for FCFA amounts, telephone numbers, and invoice sequences in French-speaking Africa.

## Installation

```sh
go get github.com/Demetrius-ch/go-fcfa
```

Requires Go 1.21 or newer. The module uses the standard library only.

## Money / Argent

```go
fmt.Println(money.Format(1500000))
fmt.Println(money.ToWords(1250))
n, err := money.Parse("1 500 000 XAF")
```

## Phone / Téléphone

```go
n, err := phone.Parse("+236 75 12 34 56", "CF")
fmt.Println(n.E164)
fmt.Println(n.Operator)
```

## Invoice / Facture

```go
g, err := invoice.New("FAC-{YYYY}-{SEQ:5}", invoice.NewMemoryStore())
s, err := g.Next(context.Background(), "sales")
fmt.Println(s) // FAC-2026-00001
```

## Supported countries / Pays supportés

| ISO | Calling code | National length | Notes |
|---|---:|---:|---|
| CF | +236 | 8 | Partial; prefixes marked TODO: verify |
| CM | +237 | 9 | Partial operator prefixes |
| TD | +235 | 8 | Partial; verify prefixes |
| CG | +242 | 9 | Partial; verify prefixes |
| GA | +241 | 8 | Partial; verify prefixes |
| GQ | +240 | 9 | National length; operator list pending |
| CI | +225 | 10 | Partial operator prefixes |
| SN | +221 | 9 | Partial operator prefixes |
| ML | +223 | 8 | Partial; verify prefixes |
| BF | +226 | 8 | Partial; verify prefixes |
| BJ | +229 | 8 | Partial; verify prefixes |
| TG | +228 | 8 | Partial; verify prefixes |
| NE | +227 | 8 | Partial; verify prefixes |

Numbering plans change. Operator allocations and migrations should always be checked against the current national regulator. Use `phone.RegisterCountry` to replace or extend a plan in your application.

## Contributing / Contribution

See [CONTRIBUTING.md](CONTRIBUTING.md). Prefix submissions must include a citation to the national regulator or ITU plan.

## Roadmap

- Expand exact, sourced operator prefixes
- PostgreSQL/MySQL/Redis store adapters in examples
- Additional variants and currency labels
- More African country numbering plans
