package verifier_test

import (
	"strings"
	"testing"

	"quantumguard/verifier"
)

// Red-team 2026-12-16 OP-WO-R1: bundle encoding malleability.
func TestVerifyJSON_StrictBundleParsing(t *testing.T) {
	good := string(load(t, "01_known_good.json"))
	if r := verifier.VerifyJSON([]byte(good)); r.Verdict != verifier.PASS {
		t.Fatalf("known-good must still PASS, got %s %s", r.Verdict, r.Reason)
	}
	dup := strings.TrimSpace(good)
	dup = dup[:len(dup)-1] + `,"version":"1"}`
	cases := map[string]string{
		"duplicate key":    dup,
		"case-variant key": strings.Replace(good, `"version"`, `"VERSION"`, 1),
		"unknown field":    strings.TrimSpace(good)[:len(strings.TrimSpace(good))-1] + `,"extra":"x"}`,
		"non-string field": strings.Replace(good, `"version": "1"`, `"version": 1`, 1),
	}
	for name, data := range cases {
		if data == good {
			t.Fatalf("%s: mutation did not apply", name)
		}
		if r := verifier.VerifyJSON([]byte(data)); r.Verdict != verifier.INDETERMINATE {
			t.Fatalf("%s: want INDETERMINATE, got %s", name, r.Verdict)
		}
		if _, err := verifier.CanonicalBytes([]byte(data)); err == nil {
			t.Fatalf("%s: CanonicalBytes must reject", name)
		}
	}
}

func TestVerify_CanonicalBase64Only(t *testing.T) {
	base := verifier.Bundle{
		Version: "1", Alg: "ed25519",
		PayloadHash: strings.Repeat("0", 64),
		Signature:   strings.Repeat("0", 128),
		PublicKey:   strings.Repeat("0", 64),
	}
	for _, payload := range []string{"eB==", "eA==\n", " eA==", "eA"} {
		b := base
		b.Payload = payload
		if r := verifier.Verify(b); r.Verdict != verifier.INDETERMINATE {
			t.Fatalf("payload %q: want INDETERMINATE, got %s", payload, r.Verdict)
		}
	}
}

// Red-team R8: CanonicalBytes must not accept what v1 rejects.
func TestCanonicalBytes_StrictAndHashAgreement(t *testing.T) {
	good := string(load(t, "01_known_good.json"))
	upper := strings.Replace(good,
		"71b8737c3c1128bb466c53e821f5cf1a1e765b82041a60c46672226b73a16dfc",
		"71B8737C3C1128BB466C53E821F5CF1A1E765B82041A60C46672226B73A16DFC", 1)
	if upper == good {
		t.Fatal("uppercase mutation did not apply")
	}
	if _, err := verifier.CanonicalBytes([]byte(upper)); err == nil {
		t.Fatal("uppercase payload_hash must be rejected")
	}
	mismatch := strings.Replace(good,
		"71b8737c3c1128bb466c53e821f5cf1a1e765b82041a60c46672226b73a16dfc",
		strings.Repeat("0", 64), 1)
	if _, err := verifier.CanonicalBytes([]byte(mismatch)); err == nil {
		t.Fatal("payload/hash mismatch must be rejected")
	}
}
