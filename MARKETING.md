# QuantumGuard — Marketing Hub

**Status:** Source and `v1.0.0` are public. Pricing decided 2026-12-12: Operator $49 / Command $149 / Agency $399 / Foundry $790, pay once. Live checkout links verified 2026-12-13; retired $490/$1,495 links must not be used. Do not publish a list price a link does not charge.  
**Product truth:** v1 is classical (Ed25519), deterministic, offline. Opt-in PQC path calls the real `qg-mldsa65` crate and does not change the v1 verdict. It is not a product quantum-resistance claim until a release process locks it.

---

## 1. Positioning (one sentence)

QuantumGuard is a single deterministic evidence verifier that returns only PASS, FAIL, or INDETERMINATE — no network, no clocks, no external trust.

## 2. Core message

Most verification systems quietly depend on time, registries, or multiple code paths.  
QuantumGuard does not.

- One verifier
- Two interfaces (CLI + HTTP)
- Three possible answers
- Same bytes → same verdict, always

v1 is frozen and proven.  
Post-quantum (ML-DSA-65) is the next track, not a claim we make today.

## 3. Audience

Primary:
- Security engineers building offline / air-gapped attestation flows
- Teams that need replayable, auditable verification
- Builders who want a clean classical baseline before PQC migration

Secondary:
- Cryptography-curious developers
- Operators who hate non-deterministic tooling

## 4. What we claim (and what we don’t)

**We claim**
- Deterministic verification
- Single shared verifier for CLI and HTTP
- Explicit three-verdict model
- Fully offline operation
- Frozen, inspectable v1 contract
- Dual license (MIT OR Apache-2.0) for public source

**We do not claim**
- Post-quantum security (not shipped)
- Key distribution or trust anchors
- Freshness / timestamp validation
- Production hardening beyond the proven contract

## 5. GitHub storefront model

| Layer | Repo | Visibility | Role |
|-------|------|------------|------|
| Open core | [quantumguard](https://github.com/danpennic-sys/quantumguard) | Public | Source, CONTRACT-v1, vectors, CLI/HTTP |
| Operator Pack | [quantumguard-operator](https://github.com/danpennic-sys/quantumguard-operator) | Public (currently) | Release binaries + checksums, runbooks, LICENSE.json, support |

**Fulfillment**

1. Buyer pays (Stripe Checkout or invoice).
2. Buyer gets the Operator Pack materials (tarball + `LICENSE.json`) and support. The `quantumguard-operator` repo is currently public, so do not sell exclusive repo access.
3. Public README links to purchase contact; licensed materials are delivered to buyers.

**Pricing (list)**  
- Operator $49 / Command $149 / Agency $399 / Foundry $790, pay once
- Checkout: [Operator $49](https://buy.stripe.com/4gMcN6b5wcot9FhfsR0ZW0b) · [Command $149](https://buy.stripe.com/fZu14o5Lc4W1bNp5Sh0ZW09) · [Agency $399](https://buy.stripe.com/28E9AUflMgEJ3gT4Od0ZW0a) · [Foundry $790](https://buy.stripe.com/aFa9AUflM0FL7x9fsR0ZW07)  
- Air-gap / site license: custom  
Contact: danpennic@gmail.com

See `docs/OPERATOR-PACK-CHECKOUT.md` for the fulfillment runbook.

## 6. Short announcement (copy-paste)

**GitHub / X / LinkedIn**

QuantumGuard v1 is public.

A single deterministic evidence verifier.  
CLI and HTTP call the exact same code.  
Only three answers: PASS · FAIL · INDETERMINATE.  
No network. No wall-clock. No external trust.

Contract is frozen. Tests are green.  
PQC track (ML-DSA-65) is reserved, not invented.

Operator Pack (release binaries with checksums + air-gap runbooks): contact danpennic@gmail.com

→ https://github.com/danpennic-sys/quantumguard

## 7. Longer announcement (blog / README hero)

Most “verifiers” are actually distributed systems in disguise.  
They call out to registries, check clocks, or maintain multiple code paths that slowly diverge.

QuantumGuard is the opposite.

v1 ships one pure function:

    evidence bytes → PASS | FAIL | INDETERMINATE

That function is used by both the CLI and the HTTP `/verify` endpoint.  
Same input always produces the same output. No network. No time. No second implementation.

The contract is frozen in `CONTRACT-v1.md`.  
Conformance vectors prove CLI ↔ HTTP equivalence.  
The gaps board in `PATCHES.md` stays honest about everything that is still missing — including post-quantum signatures.

This is the baseline.  
Everything else layers on top without breaking the invariants.

## 8. Channel plan (lightweight)

| Channel        | Action                                      | Priority |
|----------------|---------------------------------------------|----------|
| GitHub public  | Open core + storefront section in README    | Done     |
| GitHub        | Operator Pack license repo (public for now) | Done     |
| Stripe         | Checkout for Operator Pack                  | Live     |
| X / Twitter    | Post short announcement                     | High     |
| LinkedIn       | Post longer version                         | Medium   |
| Docs / blog    | Optional deeper write-up later              | Low      |

No paid ads until first design partners. Product is the proof.

## 9. Success signal for this push

- Public repo clonable; `go test ./...` passes
- Operator Pack materials structured and deliverable; repo visibility decided explicitly
- Announcement states only what is true
- No one can honestly accuse the project of claiming PQC before it exists

---

**Discipline:** Marketing must lag the product.  
Never sell the future track as present capability.

