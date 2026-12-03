# Stack

## Used

| Tool | Why |
|---|---|
| Go >= 1.23 | Oldest supported release line; one toolchain covers build, test and format. |
| Go modules | Module definition and dependency verification (`go.sum`). The library uses the standard library only. |
| gofmt + go vet | The canonical formatter and static checks; no configuration to maintain. |
| go test (race detector, cover) | Built-in tests, runnable examples, race detection and coverage. |
| POSIX sh + awk | Used only by the lite skill scripts in `skill/finops-savings-plan/scripts/`. |

All gates run locally through `scripts/check`. The repository has no CI workflows.

## Discarded

| Tool | Why not |
|---|---|
| testify | The standard `testing` package keeps the module dependency-free. |
| Makefile or shell scripts for gates | Not portable to Windows; the gates are a Go program. |
| Network-based cloud SDKs | Out of scope: the tool works only from exported files. |
