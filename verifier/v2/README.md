# QuantumGuard Verifier v2 (PQC Track)

**Status:** Opt-in call to `qg-mldsa65-verify`. Not a product quantum-resistance claim.  
**Algorithm target:** ML-DSA-65  
**Governing documents:** `../../CONTRACT-v1.md` (frozen). `../../CONTRACT-PQC-1.md` still records the stub-era verdict table.

## Rules

- v1 code remains completely untouched (`verifier/verifier.go`).
- PQC-1 is opt-in (`--pqc` / `?pqc=true`). Default `pqc` is JSON `null`.
- The PQC result never changes the v1 verdict, HTTP status, or CLI exit code.
- Message bytes come only from `verifier.CanonicalBytes` (raw `payload_hash`).
- No hybrid signatures. No algorithm negotiation.
- Missing binary, bad JSON, or `stub: true` from the binary → `INDETERMINATE`, `stub: false`.
- Crate `FAIL` on a non-zero exit is kept as `FAIL`. It is not rewritten to unavailable.

## Current contents

- `pqc.go` — binary caller + combined CLI/HTTP envelope
- Replay goldens under `../../vectors/v2/`
