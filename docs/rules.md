# Rules

Every estimate is a documented formula over the monthly cost; the assumptions are visible in every report.
All rules are heuristics: validate peaks, contracts and dependencies before acting.

## SK079-R01

What: compute resource with sustained average CPU at or below the low threshold. Why: it is oversized.
Fix: move to a smaller size. Formula: `monthly_cost * rightsize_saving`. Caveat: average CPU hides peaks and memory-bound loads.

## SK079-R02

What: production compute running at least the stable hours per week with no commitment. Why: on-demand pricing for a steady load.
Fix: buy a reservation or savings plan after confirming the load is long lived. Formula: `monthly_cost * reservation_discount`. Caveat: the real discount depends on term and provider.

## SK079-R03

What: non-production environment (dev, test, qa, staging, stage, sandbox, development) running more than business hours. Why: it pays for nights and weekends.
Fix: schedule shutdown. Formula: `remaining_cost * (running_hours - business_hours) / running_hours`, where remaining_cost is reduced by R01 when both apply. Caveat: shared environments may need to stay up.

## SK079-R04

What: compute resource with CPU below the idle threshold and no meaningful network traffic. Why: it serves nothing.
Fix: stop or delete after owner confirmation. Formula: `monthly_cost`. Caveat: standby systems look idle.

## SK079-R05

What: storage not accessed for the configured days, or used below the oversized ratio of its provisioned size. Why: paying for cold or empty capacity.
Fix: archive, delete or shrink. Formula: `monthly_cost * cold_tier_saving` if unused, else `monthly_cost * (1 - used / provisioned)`. Caveat: backups and compliance data are rarely accessed on purpose.

## SK079-R06

What: resource without an owner. Why: cost without an owner cannot be reduced. Fix: tag it. Formula: no saving is estimated (0); the message shows the unowned monthly cost. Caveat: ownership may live outside the inventory.
