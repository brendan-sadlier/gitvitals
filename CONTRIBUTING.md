# Contributing

## Setup

You need Go (version in `go.mod`), `git` and
[golangci-lint](https://golangci-lint.run) v2.

```sh
make build   # bin/gitvitals
make test    # go test -race ./...
make vet
make lint
make fmt
```

All of `make test vet lint` must pass before a PR is merged. CI runs them on Linux, macOS and Windows.

## Ground rules

- **Read-only.** Scanners must never modify the repository. Run git through
  `internal/git` (argument lists, never a shell). `TestAnalysisIsReadOnly` enforces this.
- **Never print secrets.** Scanners must not include file contents in findings.
- **Deterministic output.** Findings are sorted; JSON output is covered by golden files.
- **Exit codes** are mapped only in `cmd/gitvitals/main.go`.

## Adding a rule

1. Add the ID constant and `RuleSpec` (default severity, options) in `internal/config/rules.go`.
2. Implement the scanner in `internal/scanners/<category>/`, building findings with `newFinding`.
3. Register it in that package's `Scanners()`.
4. Add unit tests, including the disabled and severity-override cases.
5. Document it in `docs/rules.md` and the README rules table.

## Tests

Fixture repositories are built at test time by `internal/testutil`
(`Fixture`, `NewRepo`), because nested `.git` directories can't be committed. After an intended change to JSON output,
regenerate golden files with
`go test ./internal/report -update` and review the diff.

## Releases

Push a tag such as `v0.1.0`. The release workflow runs GoReleaser.