package v2_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"quantumguard/verifier"
	v2 "quantumguard/verifier/v2"
)

func load(t *testing.T, name string) []byte {
	t.Helper()
	candidates := []string{
		filepath.Join("..", "..", "vectors", name),
		filepath.Join("vectors", name),
	}
	for _, p := range candidates {
		data, err := os.ReadFile(p)
		if err == nil {
			return data
		}
	}
	t.Fatalf("could not load vector %s", name)
	return nil
}

func loadV2(t *testing.T, name string) []byte {
	t.Helper()
	candidates := []string{
		filepath.Join("..", "..", "vectors", "v2", name),
		filepath.Join("vectors", "v2", name),
	}
	for _, p := range candidates {
		data, err := os.ReadFile(p)
		if err == nil {
			return data
		}
	}
	t.Fatalf("could not load v2 vector %s", name)
	return nil
}

func TestVerifyPQC_UsesCanonicalBytes(t *testing.T) {
	good := v2.VerifyPQC(load(t, "01_known_good.json"))
	if good.Verdict != verifier.INDETERMINATE {
		t.Fatalf("expected INDETERMINATE (binary absent or incomplete), got %s", good.Verdict)
	}
	if good.Alg != "ml-dsa-65" || good.Stub {
		t.Fatalf("real path metadata: alg=%s stub=%v", good.Alg, good.Stub)
	}
	// Real path requires qg-mldsa65-verify on PATH or QG_MLDSA65_BIN.
	// When the binary is absent the result is INDETERMINATE with E_PQC_UNAVAILABLE.

	incomplete := v2.VerifyPQC(load(t, "05_incomplete.json"))
	if incomplete.Verdict != verifier.INDETERMINATE {
		t.Fatalf("incomplete must be INDETERMINATE, got %s", incomplete.Verdict)
	}
	if incomplete.Reason == good.Reason {
		t.Fatal("PQC path did not consult canonical_bytes: incomplete and known-good share a reason")
	}
	if wantPrefix := "canonical_bytes: "; len(incomplete.Reason) < len(wantPrefix) || incomplete.Reason[:len(wantPrefix)] != wantPrefix {
		t.Fatalf("incomplete reason must be canonical_bytes-prefixed, got %q", incomplete.Reason)
	}
}

func TestVerifyPQC_Deterministic(t *testing.T) {
	data := load(t, "01_known_good.json")
	a := v2.VerifyPQC(data)
	b := v2.VerifyPQC(data)
	if a != b {
		t.Fatalf("PQC path is not deterministic: %+v vs %+v", a, b)
	}
}

func TestPQCNeverChangesV1(t *testing.T) {
	cases := []struct {
		file string
		want verifier.Verdict
	}{
		{"01_known_good.json", verifier.PASS},
		{"02_tampered_payload.json", verifier.FAIL},
		{"03_signature_failure.json", verifier.FAIL},
		{"04_hash_mismatch.json", verifier.FAIL},
		{"05_incomplete.json", verifier.INDETERMINATE},
		{"06_unsupported_alg.json", verifier.INDETERMINATE},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			data := load(t, tc.file)
			direct := verifier.VerifyJSON(data)
			off := v2.Verify(data, false)
			on := v2.Verify(data, true)

			if direct.Verdict != tc.want {
				t.Fatalf("v1 drifted: want %s got %s (%s)", tc.want, direct.Verdict, direct.Reason)
			}
			if off.Verdict != direct.Verdict || off.Code != direct.Code || off.Reason != direct.Reason {
				t.Fatalf("disabled envelope changed v1: %+v vs %+v", off, direct)
			}
			if on.Verdict != direct.Verdict || on.Code != direct.Code || on.Reason != direct.Reason {
				t.Fatalf("enabled envelope changed v1: %+v vs %+v", on, direct)
			}
			if off.PQC != nil {
				t.Fatalf("disabled pqc must be null, got %+v", off.PQC)
			}
			if on.PQC == nil {
				t.Fatal("enabled pqc must be present")
			}
		})
	}
}

func TestGolden_DisabledNull(t *testing.T) {
	got := v2.Verify(load(t, "01_known_good.json"), false)
	var buf bytes.Buffer
	if err := v2.Encode(&buf, got); err != nil {
		t.Fatal(err)
	}
	want := loadV2(t, "pqc_disabled_golden.json")
	if !bytes.Equal(buf.Bytes(), want) {
		t.Fatalf("disabled golden drift\n got: %s\nwant: %s", buf.Bytes(), want)
	}
}

func TestEncode_PQCNullJSON(t *testing.T) {
	var buf bytes.Buffer
	if err := v2.Encode(&buf, v2.Verify(load(t, "01_known_good.json"), false)); err != nil {
		t.Fatal(err)
	}
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(buf.Bytes(), &raw); err != nil {
		t.Fatal(err)
	}
	if string(raw["pqc"]) != "null" {
		t.Fatalf("disabled pqc JSON must be null, got %s", raw["pqc"])
	}
}

// mldsaSizedBundle returns the known-good bundle with ML-DSA-65-sized
// (zero-filled) public_key/signature fields, so VerifyPQC reaches the
// external binary instead of stopping at the field-size pre-check.
// The v1 verdict on this bundle is not PASS; only the PQC path is tested.
func mldsaSizedBundle(t *testing.T) []byte {
	t.Helper()
	var b map[string]any
	if err := json.Unmarshal(load(t, "01_known_good.json"), &b); err != nil {
		t.Fatal(err)
	}
	b["public_key"] = strings.Repeat("00", 1952)
	b["signature"] = strings.Repeat("00", 3309)
	out, err := json.Marshal(b)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestVerifyPQC_PreservesCrateFailOnNonZeroExit(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "qg-mldsa65-verify")
	const body = "#!/bin/sh\nprintf '%s\\n' '{\"verdict\":\"FAIL\",\"code\":\"E_PQC_SIG_FAIL\",\"reason\":\"ML-DSA-65 signature verification failed\",\"alg\":\"ml-dsa-65\",\"stub\":false}'\nexit 1\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("QG_MLDSA65_BIN", script)

	got := v2.VerifyPQC(mldsaSizedBundle(t))
	if got.Verdict != verifier.FAIL || got.Code != "E_PQC_SIG_FAIL" || got.Stub || got.Alg != "ml-dsa-65" {
		t.Fatalf("exit 1 FAIL was not preserved: %+v", got)
	}
	// On a real v1 bundle the PQC fields are Ed25519-sized, so PQC stops
	// at the size pre-check and v1 is untouched.
	direct := verifier.VerifyJSON(load(t, "01_known_good.json"))
	on := v2.Verify(load(t, "01_known_good.json"), true)
	if on.Verdict != direct.Verdict || on.Code != direct.Code || on.PQC == nil || on.PQC.Verdict != verifier.INDETERMINATE || on.PQC.Code != "E_PQC_MALFORMED" {
		t.Fatalf("PQC size pre-check changed v1 or was dropped: v1=%+v envelope=%+v", direct, on)
	}
}

func TestVerifyPQC_RefusesStubReport(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "qg-mldsa65-verify")
	const body = "#!/bin/sh\nprintf '%s\\n' '{\"verdict\":\"INDETERMINATE\",\"code\":\"E_PQC_STUB\",\"reason\":\"pqc-1 stub: ML-DSA-65 not implemented\",\"alg\":\"ml-dsa-65\",\"stub\":true}'\nexit 0\n"
	if err := os.WriteFile(script, []byte(body), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("QG_MLDSA65_BIN", script)

	got := v2.VerifyPQC(mldsaSizedBundle(t))
	if got.Verdict != verifier.INDETERMINATE || got.Code != "E_PQC_UNAVAILABLE" || got.Stub || got.Reason != "qg-mldsa65-verify reported stub" {
		t.Fatalf("stub report was not refused: %+v", got)
	}
}
