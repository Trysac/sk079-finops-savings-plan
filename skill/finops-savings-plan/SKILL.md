---
name: finops-savings-plan
description: "Turn a cloud billing CSV export and a resource inventory file into a prioritized savings plan: rightsizing, reservations, scheduled shutdown, idle resources, with monthly savings estimates. Offline. Use when reducing a cloud bill from a billing export and resource inventory."
metadata:
  version: "1.0.0"
---

# FinOps savings plan (lite)

## When to use

The user wants to reduce a cloud bill, attached a cost export or inventory, asks about reserved
instances or savings plans, or asks which resources can be shut down.

## When NOT to use

- The cost of a pending Terraform change: use iac-cost-impact-review.
- LLM API spend: use llm-finops.
- Buying reservations or shutting down resources: the plan estimates savings; changes are made in the provider by you.
- No billing export: the analysis needs a billing CSV and an inventory file; it never reads cloud accounts.
- A combined review of cost, backups and IaC: the cloud-finops-iac-pack router sequences it.

## Flow

1. Ask for the cost export and the inventory as CSV, without credentials.
2. Run `sh scripts/sum-by-service.sh costs.csv` to see where the money goes.
3. Run `sh scripts/check.sh inventory.csv` to find idle resources (SK079-R04) and resources without owner (SK079-R06).
4. Review the findings with the user: peaks, contracts, standby systems.
5. Use `references/checklist.md` to cover rightsizing, reservations and scheduled shutdown by hand.
6. Write a short plan in phases: quick, medium, commitment.

## Scripts

POSIX sh and awk only; they print `file:line: RULE message` and exit 0 (no findings), 1 (findings), 2 (usage error).
Costs CSV columns: `service,resource_id,daily_cost`. Inventory columns: `resource_id,type,size,environment,cpu_avg_pct,network_mbps,owner`.

Estimates are heuristics, never a guarantee of savings.
