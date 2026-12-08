// Package v2 is the QuantumGuard PQC-1 track (ML-DSA-65).
//
// PQC-1 is an additive, opt-in layer. It does not replace v1.
// VerifyPQC calls qg-mldsa65-verify (override with QG_MLDSA65_BIN) over
// verifier.CanonicalBytes, the same 32-byte payload_hash v1 signs.
// A missing binary, unusable output, or a stub report fails closed to
// INDETERMINATE. stub is false on this path. A cryptographic FAIL from
// the binary stays FAIL and does not alter the v1 verdict.
//
// See:
//   - ../../CONTRACT-v1.md          (frozen classical contract)
//   - ../../CONTRACT-PQC-1.md       (opt-in envelope; stub-era verdict table)
//   - ../../UPGRADE-v1-to-v2.md     (normative upgrade rules)
package v2
