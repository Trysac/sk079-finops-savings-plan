# finops-savings-plan

Turn a cloud billing CSV export and a resource inventory file into a prioritized savings plan: rightsizing, reservations, scheduled shutdown and idle resources, with monthly savings estimates. Offline: no network, no cloud APIs, no environment reads. Estimates are not a guarantee of savings.

Teams with a growing cloud bill often have a cost export and an inventory but no ordered list of what to save first. The tool ranks candidate actions by estimated monthly savings, risk and effort.

## Install

```sh
go install github.com/Trysac/sk079-finops-savings-plan/cmd/savingsplan@latest
```

The binary is `savingsplan`. The free skill lives in `skill/finops-savings-plan/` and works without the CLI.

## Use it in an agent

The skill is the folder `skill/finops-savings-plan/`. Copy it to where your agent looks for skills; for Claude Code:

```sh
git clone --depth 1 https://github.com/Trysac/sk079-finops-savings-plan.git
mkdir -p ~/.claude/skills
cp -r sk079-finops-savings-plan/skill/finops-savings-plan ~/.claude/skills/
```

Start a new session and ask for the task ("Where can we cut this cloud bill?") or call it by name: `/finops-savings-plan`.

## Usage

```sh
savingsplan build --costs costs.csv --inventory inventory.csv [--format json|md]
savingsplan rules [--format json|md]
```

Costs CSV columns: `service,resource_id,daily_cost` (one row per day and resource).
Inventory CSV columns: `resource_id,type,size,environment` plus optional `cpu_avg_pct`,
`network_mbps`, `running_hours_per_week`, `commitment`, `owner`, `storage_provisioned_gb`,
`storage_used_gb`, `days_since_access`.

Example run:

```sh
savingsplan build --costs costs.csv --inventory inventory.csv --format md | head -3
```

```text
# Savings plan

Total estimated monthly savings: $1200.00
```

Every estimate is `monthly_cost * factor`. The formulas and the assumptions are printed in the report and documented in `docs/rules.md`. Assumption flags: `--low-cpu`, `--idle-cpu`, `--idle-network`, `--rightsize-saving`, `--reservation-discount`, `--business-hours`, `--stable-hours`, `--unused-days`, `--cold-tier-saving`, `--oversized-ratio`.

Rules: SK079-R01 rightsizing, R02 reservation, R03 off-hours non-production, R04 idle, R05 unused or oversized storage, R06 missing owner. See `docs/usage.md` and `docs/rules.md`.

## Exit codes

| Code | Meaning |
|---|---|
| 0 | no findings |
| 1 | findings (the plan is printed) |
| 2 | usage or input error |

## Security

See [docs/SECURITY.md](docs/SECURITY.md) for the threat model and its limits.
