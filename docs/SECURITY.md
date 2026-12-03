# Security notes

## Threat model

`github.com/Trysac/sk079-finops-savings-plan` reads two local CSV files and writes a report. It has no network access, reads no environment variables, and never executes the analysed code.

Defended:

- **Network exfiltration**: the module makes no network calls; the lite skill scripts use no network commands.
- **Environment and credential exposure**: the tool does not read environment variables and does not ask for cloud credentials.
- **Untrusted input**: malformed CSV rows and missing columns produce explicit errors (exit code 2) instead of partial silent results.
- **Non-determinism**: output is ordered and reproducible for the same input.

Not defended:

- **Malicious or oversized files**: the tool does not impose size limits on input files; very large inputs consume memory and time.
- **Estimate accuracy**: savings figures are heuristic (`monthly_cost * factor`). Wrong inventory data or wrong assumptions produce wrong estimates; the tool does not verify them against the provider's bill.
- **Report handling**: generated reports may contain resource identifiers and owners; the tool does not redact them.
- **Dependency supply chain**: the library has no third-party dependencies, but the Go toolchain itself is trusted.

## Reporting

To report a vulnerability, open a private report with the repository owner rather than a public issue.
