package verifier

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"testing"
)

func bundle(pub, sig []byte) []byte {
	payload := []byte("hello")
	h := sha256.Sum256(payload)
	b, _ := json.Marshal(map[string]string{
		"version":      "1",
		"payload":      base64.StdEncoding.EncodeToString(payload),
		"payload_hash": hex.EncodeToString(h[:]),
		"signature":    hex.EncodeToString(sig),
		"public_key":   hex.EncodeToString(pub),
		"alg":          "ed25519",
	})
	return b
}

func TestDegenerateForgedFails(t *testing.T) {
	pub := make([]byte, 32)
	pub[0] = 1
	sig := make([]byte, 64)
	sig[0] = 1
	if r := VerifyJSON(bundle(pub, sig)); r.Verdict != FAIL {
		t.Fatalf("forged %v", r)
	}
}

func TestLegitPasses(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	h := sha256.Sum256([]byte("hello"))
	sig := ed25519.Sign(priv, h[:])
	if r := VerifyJSON(bundle(pub, sig)); r.Verdict != PASS {
		t.Fatalf("legit %v", r)
	}
}
