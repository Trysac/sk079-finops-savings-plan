# Rule-based savings engine over two CSV inputs with documented formulas

Status: accepted (generated, pending human review)

## Context

Teams have a billing export and an inventory but no prioritized savings plan. The tool must be offline, deterministic and transparent about how each estimate is computed.

## Decision

Implement a stdlib-only Go library and CLI. Costs are averaged per resource and multiplied by 30. Six rules (SK079-R01..R06) each apply a documented factor kept in an editable Assumptions struct. R01 and R03 share cost so savings never double count. Actions are sorted by savings, then risk, resource and rule id. Size, row and range limits return a typed Error with stable codes.

## Consequences

Estimates are simple and auditable but heuristic and sensitive to the assumptions. Output is byte-identical across runs. JSON keys use Go field names. Real pricing is out of scope; users tune the assumption flags.
