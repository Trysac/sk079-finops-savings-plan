# Project record

## Objective

Help teams with a growing cloud bill decide which savings to pursue first. The tool turns a cloud billing CSV export and a resource inventory file into a prioritized savings plan covering rightsizing, reservations, scheduled shutdown, idle resources, and storage, with monthly savings estimates, risk and effort for each action.

## Scope

- In scope: the `savingsplan` CLI (`build` and `rules` commands), the public API of the `finopssavingsplan` package, output in JSON and Markdown, the free lite skill and the paid pro pack.
- Out of scope: connecting to cloud providers, purchasing reservations, live pricing, and guaranteeing savings.

## Timeline

| Date | Event |
|---|---|
| 2026 | Repository created from the factory utility template. |

## Effort metrics

Measured values only; a value that has not been measured stays "pending measurement".

| Metric | Value |
|---|---|
| Tokens (input / output) | 478545 / 202882 |
| Hours (human) | pending measurement |
| Cost (USD) | 1.3026 |

## Factory run sk079 (measured from API usage)

| Date (UTC) | Phase | Model | Batch | Input | Output | Cache write | Cache read | Cost (USD) |
|---|---|---|---|---|---|---|---|---|
| 2026-12-03 | generation | claude-sonnet-5-5 | yes | 4483 | 128000 | 5250 | 0 | 0.6550 |
| 2026-12-03 | generation | claude-sonnet-5-5 | yes | 4483 | 55489 | 0 | 5250 | 0.2822 |
| 2026-12-03 | fix-1 | claude-sonnet-5-5 | no | 10 | 1622 | 9926 | 81388 | 0.0492 |
| 2026-12-03 | audit | claude-sonnet-5-5 | no | 10 | 5606 | 36232 | 118044 | 0.1585 |
| 2026-12-03 | fix-2 | claude-sonnet-5-5 | no | 20 | 6445 | 25572 | 255525 | 0.1540 |
| 2026-12-03 | docs | claude-haiku-5-5 | no | 9332 | 5720 | 0 | 0 | 0.0038 |

Total: $1.3026. Prices: Anthropic list prices. Providers serve the current version of each model id, so the date tells which version answered; versions, launch stages and price sources per line are in the factory's model register (docs/MODELS.md).
