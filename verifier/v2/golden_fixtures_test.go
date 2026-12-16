package v2_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"quantumguard/verifier"
	v2 "quantumguard/verifier/v2"
)

// TestGoldenFixtures_LoadedAndByteExact enforces every fixture under
// vectors/v2/ (OP-WO-000002). Each golden must decode as a Combined
// envelope, carry exactly the expected verdict/code/stub values, and
// re-encode byte-identically through v2.Encode. Tampering with any
// fixture field fails this test.
//
// Scope: this locks envelope format and values only. It is not a PQC
// product claim, and a v1 bundle still cannot get PQC PASS.
func TestGoldenFixtures_LoadedAndByteExact(t *testing.T) {
	cases := []struct {
		file       string
		pqcVerdict verifier.Verdict // "" means pqc must be null
		pqcCode    string
		pqcStub    bool
	}{
		{"pqc_disabled_golden.json", "", "", false},
		{"pqc_stub_golden.json", verifier.INDETERMINATE, "", true},
		{"pqc_real_pass_golden.json", verifier.PASS, "OK", false},
		{"pqc_real_fail_golden.json", verifier.FAIL, "E_PQC_SIG_FAIL", false},
	}
	for _, tc := range cases {
		t.Run(tc.file, func(t *testing.T) {
			want := loadV2(t, tc.file)
			var got v2.Combined
			if err := json.Unmarshal(want, &got); err != nil {
				t.Fatalf("golden does not decode as Combined: %v", err)
			}
			if got.Verdict != verifier.PASS || got.Code != "OK" || got.Reason != "valid" {
				t.Fatalf("v1 envelope drift: %+v", got)
			}
			if tc.pqcVerdict == "" {
				if got.PQC != nil {
					t.Fatalf("pqc must be null, got %+v", got.PQC)
				}
			} else {
				if got.PQC == nil {
					t.Fatal("pqc must be present")
				}
				if got.PQC.Verdict != tc.pqcVerdict || got.PQC.Code != tc.pqcCode ||
					got.PQC.Alg != "ml-dsa-65" || got.PQC.Stub != tc.pqcStub {
					t.Fatalf("pqc envelope drift: %+v", got.PQC)
				}
			}
			var buf bytes.Buffer
			if err := v2.Encode(&buf, got); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(buf.Bytes(), want) {
				t.Fatalf("golden re-encode drift\n got: %s\nwant: %s", buf.Bytes(), want)
			}
		})
	}
}
