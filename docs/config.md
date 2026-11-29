# Configuration formats

All config files carry `version: 1`. Unknown fields are rejected.

## satellite.yaml

| Field | Type | Required | Notes |
| --- | --- | --- | --- |
| `version` | int | yes | must be `1` |
| `name` | string | yes | mission-unique name |
| `subsystems` | list | yes | at least one; names unique |
| `subsystems[].name` | string | yes | used as telemetry prefix |
| `subsystems[].initial` | map[string]float | no | starting values |
| `telemetry` | list | no | channel declarations |
| `telemetry[].name` | string | yes | unique, `subsystem.field` |
| `telemetry[].type` | string | no | float, int, bool, enum |
| `telemetry[].unit` | string | no | display only |
| `telemetry[].min` | float | no | must not exceed `max` |
| `telemetry[].max` | float | no | |
| `commands` | list | no | known command names |
| `commands[].name` | string | yes | unique |
| `commands[].description` | string | no | documentation only |

## procedure.yaml

| Field | Type | Required | Notes |
| --- | --- | --- | --- |
| `version` | int | yes | must be `1` |
| `name` | string | yes | |
| `steps` | list | yes | at least one |

Each step has exactly one action:

| Action | Fields | Meaning |
| --- | --- | --- |
| `send` | `command` | send a known command |
| `wait` | `ticks` | advance virtual time |
| `assert` | `channel`, one of `equals`/`above`/`below` | check now |
| `inject` | `fault`, `ticks`, `magnitude` | start a fault |
| `expect` | `channel`, one of `equals`/`above`/`below`, `within` | wait for a condition |

Known faults: `brownout`, `sensor_drift`, `comms_blackout`.

## invariants.yaml

| Field | Type | Required | Notes |
| --- | --- | --- | --- |
| `version` | int | yes | must be `1` |
| `name` | string | no | |
| `rules` | list | yes | at least one |
| `rules[].name` | string | yes | used in reports |
| `rules[].channel` | string | yes | must exist in telemetry |
| `rules[].min` | float | no | at least one bound required |
| `rules[].max` | float | no | |

Invariants are checked on every telemetry event of every verified seed.
