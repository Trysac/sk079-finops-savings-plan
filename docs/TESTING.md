# Testing

## Running

```sh
go test -cover ./...      # tests with coverage summary
go run ./scripts/check    # every local gate
```

## Policy

- Every rule (SK079-R01 to SK079-R06) has at least one positive and one negative fixture case in unit and end-to-end tests.
- Tests exercise the public API. They assert return values, returned errors and exit codes.
- Fixtures live under `tests/fixtures`. A fixture file never keeps a build or tool configuration file name: such files are stored with a `.txt` suffix and the test copies the fixture folder to a temporary directory, restoring the real names before running.
- Insecure samples in fixtures are inert data and are never executed.
- Tests are deterministic: no network, no wall clock, no environment reads, no dependence on test order.
- Output is checked for byte-identical results across repeated runs on the same input.

## Layout

`<file>_test.go` sits next to the file it tests. Fixtures and golden files go in `tests/fixtures`.
