# Contributing

## Adding a country or operator

1. Use the national regulator or ITU numbering plan as the source.
2. Add exact national length and verified prefix allocations only.
3. Mark uncertain data with `TODO: verify`.
4. Include a source URL or regulator name in `Country.Source`.
5. Add the country's national digit grouping and a trunk prefix only when the regulator confirms one.
6. Add operator data as `phone.OperatorPrefix{Prefix: "75", Operator: phone.Telecel}`; prefixes are matched against national digits, with the longest match taking priority.
7. Add table-driven tests and a fuzz case where relevant.

Do not add guessed prefixes or allocator data. Numbering plans change, so contributors should include the verification date in the pull request.
An identified prefix means the original operator; number portability may change the current operator. Valid numbers with unknown prefixes must remain valid and have an empty operator.

## Development

```sh
go fmt ./...
go test -race ./...
go vet ./...
```

Pull requests should preserve Go 1.21 compatibility and stdlib-only dependencies.
