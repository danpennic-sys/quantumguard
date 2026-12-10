# Receipt Validation Draft (RV)

**Status:** Draft only — nothing run, nothing applied.

## Test Cases

- **RV-001**: valid ack, genesis `prev_hash`, UUID v4, sorted-key JSON, stub digest recomputed independently, `latest.hash` = SHA-256 of stored bytes
- **RV-002**: second receipt chains `prev_hash`, first file unchanged
- **RV-003 / 004 / 005**: bad action, non-hex hash, empty gate — all exit 3, nothing written
- **RV-006**: fail action writes a Failed receipt with reason `E_POLICY`
- **RV-007**: shell passes operator-id, timeout printed not applied

## Gaps / Findings (recorded, not fixed)

- `prev_hash` is trusted from `latest.hash` with no check the previous file matches it
- receipt timestamp is wall-clock
- non-hex garbage in `latest.hash` is accepted with no validation

These findings are recorded as-is. They conflict with QuantumGuard architectural invariants (no wall-clock dependency, verification as pure function of evidence bytes, deterministic offline behavior). Skeptic review recommended before any implementation or application.

---

Pushed as draft for review. No code executed. No changes applied to verifier or receipt logic.
