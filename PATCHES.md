# Gaps Board — Updated 2026-11-28 (product PQC path established)

Checked against `main` and tag `v1.0.0` (`28045276`).
`go test -race ./...` re-run locally on go1.23.12 linux/amd64 on 2026-10-28: PASS.
The six v1 vectors were re-run through `qg verify`: 01 PASS, 02–04 FAIL, 05–06 INDETERMINATE.
2026-11-10: the PQC row below now records the unwired Rust NIST run. The 2026-10-28 Go check was not re-run for this note.
2026-11-18: yearly checkout figure corrected from $1,490 to $1,495. Live link unit_amount is 149500 cents. The $490 one-time link (49000 cents) was re-read the same day and left unchanged.
2026-11-22: those two live links were re-read. One-time is still 49000 cents USD. Yearly is still 149500 cents USD per year. No price was changed. The landing-site link that contains both items is recorded in `docs/OPERATOR-PACK-CHECKOUT.md`.
2026-11-28: product `--pqc` path now calls the real `qg-mldsa65-verify` binary. Not a product quantum-resistance claim until release locks it.
2026-12-11 correction: the v2 PASS/FAIL golden fixtures are not loaded by any test, so they are not locked/enforced yet; and PQC cannot PASS on a v1 bundle (Ed25519-sized fields, no hybrid format). Buyer-facing signed-binary/private-repo claims corrected in README/MARKETING; v1.0.0 binaries are unsigned with checksums and quantumguard-operator is currently public.

2026-12-16 correction (OP-WO-000001): the $490 one-time and $1,495/year Operator Pack checkout links recorded below are SUPERSEDED / RETIRED for new buyers. Current pricing is the pay-once ladder: Operator $49 / Command $149 / Agency $399 / Foundry $790. Do not present the retired links below as current checkout.
2026-12-16 correction (OP-WO-000002): v2 golden fixtures under vectors/v2/ are loaded and byte-checked by verifier/v2/golden_fixtures_test.go. They lock envelope format/values only; they are not a PQC product claim and a v1 bundle still cannot get PQC PASS.

## Frozen / Done

| Item                              | Status      |
|-----------------------------------|-------------|
| QuantumGuard Contract v1          | **FROZEN**  |
| Shared deterministic verifier     | DONE        |
| CLI (`qg verify`)                 | DONE        |
| HTTP `/verify`                    | DONE        |
| CLI ↔ HTTP equivalence            | BY CONSTRUCTION |
| Conformance vectors (v1)          | DONE        |
| Three-verdict model               | LOCKED      |
| v1 → v2 Upgrade Contract          | **WRITTEN** |
| Tagged release `v1.0.0`           | **DONE** (published 2026-09-28). Unsigned binaries + `SHA256SUMS.txt`. Not HSM-signed. Do not move this tag. |
| Go CI on `main`                   | **DONE** (`.github/workflows/ci.yml`). Node publish workflow removed 2026-10-26. |
| Operator Pack checkout (one-time) | **SUPERSEDED / RETIRED** — historical link https://buy.stripe.com/5kQaEYc9AewBaJleoN0ZW01 ($490); not current checkout, see 2026-12-16 correction above |
| Operator Pack checkout (yearly)   | **SUPERSEDED / RETIRED** — historical link https://buy.stripe.com/cNibJ24H8gEJcRteoN0ZW02 ($1,495/year); not current checkout, see 2026-12-16 correction above |

Normative docs:
- `CONTRACT-v1.md`
- `UPGRADE-v1-to-v2.md`

`main` has moved past `v1.0.0` (reason codes, VM-EXPORT-BUNDLE-001, the Rust ML-DSA crate, CI). That delta is not a new release. Cutting another tag is a product decision, not a docs fix.

## PQC Track (v2)

| Item                              | Status                |
|-----------------------------------|-----------------------|
| ML-DSA-65 decision                | LOCKED                |
| Type-Prefixed / versioned design  | DOCUMENTED            |
| `CONTRACT-PQC-1.md`               | WRITTEN (stub)        |
| `verifier/v2` package             | STUB SHIPPED          |
| CLI `--pqc` / HTTP `?pqc=true`    | SHIPPED (opt-in stub) |
| Envelope goldens (`vectors/v2`)   | SHIPPED               |
| filippo.io/mldsa integration      | NOT STARTED           |
| Actual ML-DSA-65 verification     | NOT STARTED           |
| `CONTRACT-PQC-1.md`               | WRITTEN               |
| `verifier/v2` package             | REAL PATH SHIPPED     |
| CLI `--pqc` / HTTP `?pqc=true`    | SHIPPED (opt-in real) |
| Envelope goldens (`vectors/v2`)   | Loaded + byte-checked by `verifier/v2/golden_fixtures_test.go` (OP-WO-000002); envelope format/values only, not a PQC product claim |
| filippo.io/mldsa integration      | NOT STARTED           |
| Actual ML-DSA-65 verification     | Product `--pqc` path calls `qg-mldsa65-verify`. NIST ACVP in `rust/qg-mldsa65`. Not a product quantum-resistance claim until release locks it. |

## Still Open

| Item                        | Status                                                                 |
|-----------------------------|------------------------------------------------------------------------|
| Chat proxy payload          | **RETIRED 2026-09-12** — operatorpagesllc archived path; not in this tree |
| Next tag after `v1.0.0`     | NOT CUT. Do not retag or move `v1.0.0`.                                |

## Discipline

- v1 is read-only.
- All PQC work lives under the v2 track and must obey `UPGRADE-v1-to-v2.md`.
- No silent modification of frozen behavior.
- Replay harness remains the arbiter of correctness.
- Chat proxy retirement is not a verifier change.
- One verdict path. `rust/qg-mldsa65` and the VM-EXPORT tools do not replace `qg`.
- Fulfillment remains manual (collaborator invite or signed drop). No webhook auto-mint.
