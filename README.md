# QuantumGuard

Deterministic evidence verification. No network. No wall-clock. No external trust.

**Operator Pages QuantumGuard.** This project is not QuantumGuard, Inc. (qguard.net) and not the unrelated QuantumGuardAI repository.

**Claims card (v1):** Ed25519 only. One verifier. CLI and HTTP return only PASS, FAIL, or INDETERMINATE. The opt-in PQC path (`--pqc` / `?pqc=true`) calls the real `qg-mldsa65` crate. It does not change the v1 verdict. It is not a product quantum-resistance claim until a release process locks it. Release `v1.0.0` is the frozen drop. Operator Pack pricing updated 2026-12-12; live checkout links verified 2026-12-13.

**v1 Status: FROZEN** (2026-09-09)  
See `CONTRACT-v1.md` for the normative specification. Gaps board: `PATCHES.md`.

## Pinning declaration (general)

QuantumGuard commercial packs, Operator Packs, Seal products, and any artifact that claims independent re-verification are pinned to **QuantumGuard v1** (release `v1.0.0`, CONTRACT-v1).

- The verifier binary used for paid work is a specific, immutable v1 build.
- Artifacts re-verify only under that pinned v1 binary.
- Later versions (v2+) are separate products. They do not validate, supersede, or silently upgrade v1 artifacts.
- Open-core development may continue. The v1 tag and the pinned v1 binary used in commercial fulfillment do not move.

Buyers who require long-term re-verification stay on the v1 pin unless they explicitly purchase a migration.

## Contract v1 (frozen)

```json
{
  "version": "1",
  "payload": "<base64-encoded raw payload bytes>",
  "payload_hash": "<hex-encoded SHA-256 of the raw payload bytes>",
  "signature": "<hex-encoded 64-byte Ed25519 signature over the raw 32-byte payload_hash>",
  "public_key": "<hex-encoded 32-byte raw Ed25519 public key>",
  "alg": "ed25519"
}
```

### Verdict rules

| Condition                                         | Verdict        |
|---------------------------------------------------|----------------|
| Well-formed + hash matches + signature verifies   | `PASS`         |

PASS proves the bundle is internally consistent under the public key embedded in it. It does not by itself prove signer identity — there is no trust anchor, registry, or key pinning in v1. Consumers who need identity must pin the expected public key out of band.
| Well-formed but hash or signature wrong           | `FAIL`         |
| Malformed / incomplete / unsupported version/alg  | `INDETERMINATE`|

## Layout

```
quantumguard/
├── verifier/          # single deterministic verifier (shared)
├── cmd/qg/            # CLI: qg verify <bundle.json>
├── cmd/qg-http/       # HTTP server exposing POST /verify
├── http/              # HTTP handler package
├── vectors/           # conformance test vectors
├── evidence/          # (reserved)
├── docs/              # domain bridges
├── README.md
└── PATCHES.md
```

## Quick start

```bash
# Run unit + equivalence tests
go test ./...

# CLI
go run ./cmd/qg verify vectors/01_known_good.json

# HTTP
go run ./cmd/qg-http &
curl -s -X POST --data-binary @vectors/01_known_good.json http://localhost:8080/verify
```

## Experimental: PQC-1 (opt-in real path)

PQC-1 does **not** change v1. It is off by default (`pqc` is JSON `null`).

```bash
go run ./cmd/qg verify --pqc vectors/01_known_good.json
curl -s -X POST --data-binary @vectors/01_known_good.json 'http://localhost:8080/verify?pqc=true'
```

This path calls the real `qg-mldsa65` crate when the `qg-mldsa65-verify` binary is installed; without it, PQC returns INDETERMINATE. Note the current limit: a v1 bundle carries Ed25519-sized key/signature fields, so PQC cannot return PASS on a v1 bundle — there is no hybrid bundle format yet. It does not claim quantum resistance until a release process locks it. See `CONTRACT-PQC-1.md` (stub-era contract; see its status update).

## Conformance vectors

| Vector                        | Expected        |
|-------------------------------|-----------------|
| `01_known_good.json`          | PASS            |
| `02_tampered_payload.json`    | FAIL            |
| `03_signature_failure.json`   | FAIL            |
| `04_hash_mismatch.json`       | FAIL            |
| `05_incomplete.json`          | INDETERMINATE   |
| `06_unsupported_alg.json`     | INDETERMINATE   |

CLI and HTTP must produce identical verdicts on every vector.

## Domain profiles

QuantumGuard is integrity-only. Domain policy lives in profiles:

| Profile | Repo | Role |
|---------|------|------|
| Robotics Trust Profile (RTP) v1.0 | [robotics-trust-profile](https://github.com/danpennic-sys/robotics-trust-profile) | Kinematic / spatial / cross-sensor admissibility for robot GIRs |

Deep bridge (canonical GIR hashing, dual-verdict audit, actuation interlock):  
https://github.com/danpennic-sys/robotics-trust-profile/blob/main/docs/QUANTUMGUARD-BRIDGE.md

Also see `docs/RTP.md` in this repo for a short pointer.

## Operator Pack (commercial)

Source and CONTRACT-v1 remain free (MIT OR Apache-2.0).

**Operator Pack** adds release binaries with SHA-256 checksums (currently unsigned — verify against `SHA256SUMS.txt`), air-gap runbooks, conformance kits, license files, and support under a commercial license. All commercial fulfillment is pinned to QuantumGuard v1.

- **Pricing (decided 2026-12-12):** Operator $49 / Command $149 / Agency $399 / Foundry $790, pay once. Free `qg verify` sits below the ladder.
- **Checkout (live, verified 2026-12-13):** [Operator $49](https://buy.stripe.com/4gMcN6b5wcot9FhfsR0ZW0b) · [Command $149](https://buy.stripe.com/fZu14o5Lc4W1bNp5Sh0ZW09) · [Agency $399](https://buy.stripe.com/28E9AUflMgEJ3gT4Od0ZW0a) · [Foundry $790](https://buy.stripe.com/aFa9AUflM0FL7x9fsR0ZW07). Retired $490/$1,495 links must not be used.
- License repo: [danpennic-sys/quantumguard-operator](https://github.com/danpennic-sys/quantumguard-operator) (currently public; purchase grants support and licensed materials, not exclusive repo access)
- Contact / support: **danpennic@gmail.com**
- Claims stay honest: no PQC, no network trust, no wall-clock inside the verifier. Re-verification uses the pinned v1 binary only.

See `MARKETING.md` and `docs/OPERATOR-PACK-CHECKOUT.md` for positioning and the fulfillment runbook.

## Non-goals (today)

- Post-quantum signatures
- Key registries / DNS / revocation
- Wall-clock or freshness checks
- Second verifier implementation
- Built-in payment integration in this public repo
- Domain geometry or kinematics (use RTP or other profiles)
- Silent upgrade of v1 artifacts to later verifier versions

## License

Licensed under either of

- Apache License, Version 2.0 ([LICENSE-APACHE](LICENSE-APACHE))
- MIT license ([LICENSE-MIT](LICENSE-MIT))

at your option.

