// SPDX-License-Identifier: MIT OR Apache-2.0
// Copyright (c) 2026 danpennic-sys

package verifier

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
)

// CanonicalBytes returns the exact message bytes the v1 verifier signs:
// the raw decoded payload_hash (32-byte SHA-256 digest as claimed in the
// bundle). PQC-1 must sign and verify this same sequence.
//
// No alternate message construction is permitted (PQC-TRACK Rule 3).
func CanonicalBytes(data []byte) ([]byte, error) {
	// Same strictness as v1 VerifyJSON (red-team R8): no duplicate or
	// case-variant or unknown fields, so PQC cannot be PASS-shaped on a
	// bundle v1 parses differently. Version/alg/signature sizes are not
	// judged here: the PQC path carries ML-DSA-sized fields.
	b, err := parseBundleStrict(data)
	if err != nil {
		return nil, fmt.Errorf("malformed JSON: %w", err)
	}
	return b.CanonicalBytes()
}

// CanonicalBytes returns the raw payload_hash bytes from a parsed bundle.
func (b Bundle) CanonicalBytes() ([]byte, error) {
	if strings.TrimSpace(b.PayloadHash) == "" {
		return nil, fmt.Errorf("missing payload_hash")
	}
	if len(b.PayloadHash) != hexHashLen || !isLowerHex(b.PayloadHash) {
		return nil, fmt.Errorf("payload_hash must be lowercase hex of %d bytes", sha256.Size)
	}
	payloadHash, err := hex.DecodeString(b.PayloadHash)
	if err != nil {
		return nil, fmt.Errorf("payload_hash is not valid hex")
	}
	// Payload/hash agreement: canonical base64 payload whose SHA-256 is
	// the claimed hash, exactly as v1 requires before PASS.
	if strings.TrimSpace(b.Payload) == "" {
		return nil, fmt.Errorf("missing payload")
	}
	payload, err := base64.StdEncoding.DecodeString(b.Payload)
	if err != nil || base64.StdEncoding.EncodeToString(payload) != b.Payload {
		return nil, fmt.Errorf("payload is not canonical base64")
	}
	computed := sha256.Sum256(payload)
	if subtle.ConstantTimeCompare(computed[:], payloadHash) != 1 {
		return nil, fmt.Errorf("payload_hash does not match SHA-256 of payload")
	}
	return payloadHash, nil
}
