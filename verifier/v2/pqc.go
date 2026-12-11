// SPDX-License-Identifier: MIT OR Apache-2.0
// Copyright (c) 2026 danpennic-sys

package v2

import (
	"encoding/hex"
	"encoding/json"
	"io"
	"os"

	"quantumguard/internal/pqcbridge"
	"quantumguard/verifier"
)

// Result is the PQC-1 verification outcome. It never replaces the v1 verdict.
type Result struct {
	Verdict verifier.Verdict `json:"verdict"`
	Code    string           `json:"code,omitempty"`
	Reason  string           `json:"reason,omitempty"`
	Alg     string           `json:"alg"`
	Stub    bool             `json:"stub"`
}

// Combined is the CLI/HTTP envelope.
//
// v1 fields (verdict, code, reason) are produced solely by verifier.VerifyJSON.
// PQC is null when the opt-in flag is disabled, and never mutates v1.
// Code is the stable, normative reason code; Reason is non-normative prose.
type Combined struct {
	Verdict verifier.Verdict `json:"verdict"`
	Code    string           `json:"code"`
	Reason  string           `json:"reason,omitempty"`
	PQC     *Result          `json:"pqc"`
}

const (
	algMLDSA65      = "ml-dsa-65"
	canonicalPrefix = "canonical_bytes: "
)

// VerifyPQC calls the real qg-mldsa65-verify binary.
// Message is only verifier.CanonicalBytes (32-byte payload_hash).
// A missing binary, unusable stdout, or a stub report fails closed to
// INDETERMINATE with stub false. A crate FAIL (non-zero exit, valid JSON)
// stays FAIL. This path does not change the v1 verdict.
func VerifyPQC(data []byte) Result {
	msg, err := verifier.CanonicalBytes(data)
	if err != nil || len(msg) != 32 {
		reason := "canonical_bytes error"
		if err != nil {
			reason = canonicalPrefix + err.Error()
		}
		return Result{Verdict: verifier.INDETERMINATE, Reason: reason, Alg: algMLDSA65, Stub: false}
	}

	var b struct {
		PublicKey string `json:"public_key"`
		Signature string `json:"signature"`
	}
	if json.Unmarshal(data, &b) != nil || b.PublicKey == "" || b.Signature == "" {
		return Result{Verdict: verifier.INDETERMINATE, Code: "E_PQC_MALFORMED", Reason: "missing public_key or signature", Alg: algMLDSA65, Stub: false}
	}

	// ML-DSA-65 field sizes: 1952-byte public key, 3309-byte signature.
	// A v1 bundle carries Ed25519-sized fields (32/64 bytes), so PQC
	// cannot PASS on a v1 bundle; say so instead of spawning the binary.
	if len(b.PublicKey) != 1952*2 || len(b.Signature) != 3309*2 {
		return Result{Verdict: verifier.INDETERMINATE, Code: "E_PQC_MALFORMED", Reason: "public_key/signature are not ML-DSA-65 sized (v1 bundles carry Ed25519-sized fields; no hybrid format yet)", Alg: algMLDSA65, Stub: false}
	}

	bin := os.Getenv("QG_MLDSA65_BIN")
	if bin == "" {
		bin = "qg-mldsa65-verify"
	}
	// Process execution, timeout, and output caps live in pqcbridge so
	// this package stays free of time/process imports (CI boundary gate).
	out, exitNonZero, err := pqcbridge.Run(bin, "--pk", b.PublicKey, "--sig", b.Signature, "--hash", hex.EncodeToString(msg))
	if r, ok := crateResult(out); ok && (err == nil || exitNonZero) {
		// A PASS claim from a process that exited non-zero is not a PASS.
		if r.Verdict == verifier.PASS && err != nil {
			return Result{Verdict: verifier.INDETERMINATE, Code: "E_PQC_UNAVAILABLE", Reason: "qg-mldsa65-verify claimed PASS but exited non-zero", Alg: algMLDSA65, Stub: false}
		}
		return r
	}
	if stubReport(out) {
		return Result{Verdict: verifier.INDETERMINATE, Code: "E_PQC_UNAVAILABLE", Reason: "qg-mldsa65-verify reported stub", Alg: algMLDSA65, Stub: false}
	}
	if err != nil {
		return Result{Verdict: verifier.INDETERMINATE, Code: "E_PQC_UNAVAILABLE", Reason: "qg-mldsa65-verify: " + err.Error(), Alg: algMLDSA65, Stub: false}
	}
	return Result{Verdict: verifier.INDETERMINATE, Code: "E_PQC_UNAVAILABLE", Reason: "bad JSON from crate", Alg: algMLDSA65, Stub: false}
}

// crateResult accepts a real crate envelope. A stub report is refused so this
// path cannot relabel it as a real verification.
func crateResult(out []byte) (Result, bool) {
	if len(out) == 0 {
		return Result{}, false
	}
	var r Result
	if json.Unmarshal(out, &r) != nil {
		return Result{}, false
	}
	switch r.Verdict {
	case verifier.PASS, verifier.FAIL, verifier.INDETERMINATE:
	default:
		return Result{}, false
	}
	if r.Stub || r.Alg != algMLDSA65 {
		return Result{}, false
	}
	r.Stub = false
	r.Alg = algMLDSA65
	return r, true
}

func stubReport(out []byte) bool {
	var r Result
	if json.Unmarshal(out, &r) != nil {
		return false
	}
	return r.Stub
}

// Verify runs the frozen v1 verifier, then optionally the PQC-1 path.
// enablePQC does not change the v1 verdict, code, reason, or evidence semantics.
func Verify(data []byte, enablePQC bool) Combined {
	v1 := verifier.VerifyJSON(data)
	out := Combined{
		Verdict: v1.Verdict,
		Code:    v1.Code,
		Reason:  v1.Reason,
		PQC:     nil,
	}
	if enablePQC {
		p := VerifyPQC(data)
		out.PQC = &p
	}
	return out
}

// Encode writes Combined with the same indent used by CLI and HTTP.
func Encode(w io.Writer, c Combined) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(c)
}
