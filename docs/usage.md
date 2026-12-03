# Usage

## Commands

- `savingsplan build --costs FILE --inventory FILE [--format json|md] [assumption flags]` builds the plan.
- `savingsplan rules [--format json|md]` prints the rule catalog.
- `savingsplan help` prints usage.

## Inputs

Costs CSV (required columns): `service`, `resource_id`, `daily_cost`. Optional column `date`: rows of the
same resource and date are summed (several line items per day), then the daily totals are averaged
and multiplied by 30. Without `date`, each row counts as one day.

Inventory CSV (required): `resource_id`, `type` (storage types: `storage`, `disk`, `volume`, `ebs`,
`s3`, `bucket`, `blob`; any other type is compute),
`size`, `environment`. Optional: `cpu_avg_pct`, `network_mbps`, `running_hours_per_week`,
`commitment` (`none`, `on-demand`, `reserved`, ...), `owner`, `storage_provisioned_gb`,
`storage_used_gb`, `days_since_access`. An empty optional value means unknown and disables the rules
that need it.

Limits: 10 MiB and 100000 rows per file. Errors carry a stable code: `invalid_input`,
`input_too_large`, `usage`.

## Assumption flags

| Flag | Default | Meaning |
|---|---|---|
| `--low-cpu` | 20 | CPU % at or below which R01 fires |
| `--idle-cpu` | 2 | CPU % below which R04 can fire |
| `--idle-network` | 0.1 | Mbps below which R04 can fire |
| `--rightsize-saving` | 0.5 | fraction of cost saved by rightsizing |
| `--reservation-discount` | 0.3 | fraction of cost saved by a reservation |
| `--business-hours` | 60 | weekly hours non-production should run |
| `--stable-hours` | 160 | weekly hours that count as 24x7 |
| `--unused-days` | 90 | days without access for R05 |
| `--cold-tier-saving` | 0.8 | fraction saved by a cold tier |
| `--oversized-ratio` | 0.5 | used/provisioned below which storage is oversized |

## Output

JSON keys are the Go field names of `Plan` and `Action`. Actions are ordered by estimated monthly
savings (descending), then risk, resource id and rule id, so output is byte-identical across runs.

## Exit codes

0 no findings, 1 findings, 2 usage or input error.
