# Architecture

## Purpose

`github.com/Trysac/sk079-finops-savings-plan` is a Go module with a root package `finopssavingsplan` and a `savingsplan` command. It reads a costs CSV and an inventory CSV, applies rules SK079-R01 to SK079-R06, and produces a savings plan ordered by estimated monthly savings. The module has no network access, reads no environment variables, and does not execute the analysed code.

## Shape

```text
caller code --> package finopssavingsplan (repository root)
                    |
                    +-- pure functions over input readers
                    +-- internal/ (optional private helpers)

cmd/savingsplan --> package finopssavingsplan
```

- **Public API**: the exported identifiers of the root package. Unexported identifiers and `internal/` packages may change without a major version.
- **Errors**: invalid input returns an error. Callers branch on returned errors with `errors.Is` where sentinel errors are exported.
- **Side effects**: the library does not print or exit. Only the `savingsplan` command writes to standard output and sets exit codes 0, 1 or 2.
- **Determinism**: the same input produces byte-identical output; actions are ordered by estimated savings.

## Quality contract

`scripts/check` defines the local gates. See [TESTING.md](TESTING.md).

## Decisions

Architecture decisions are recorded in `docs/decisions/` as numbered ADRs when such records exist.
