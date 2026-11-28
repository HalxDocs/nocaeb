# Limits and non-goals

Be honest about these in every write-up.

- **Not flight software.** No code here is intended to run on a vehicle.
- **Not physically accurate.** The subsystem models are first-order approximations.
  They are there to exercise verification mechanics, not to predict orbit or power
  budgets.
- **No hardware interfaces.** No radios, no serial buses, no ground station protocols.
- **Single-threaded engine.** Determinism currently matters more than throughput.
- **YAML format can change.** Files carry `version: 1`; a change will get a new version.
- **The UI is a viewer.** It cannot author procedures, because authoring there would
  break the deterministic contract.
- **The example mission fails on purpose.** The brownout breaches the battery
  invariant so `verify` has something real to report.
