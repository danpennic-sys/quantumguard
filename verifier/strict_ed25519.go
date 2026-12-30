package verifier

// Strict Ed25519 point checks (2026-12-24, playground patch).
//
// Plain crypto/ed25519.Verify accepts degenerate bundles: with the
// identity point as public key, identity R, and S=0, the verification
// equation holds for any message — no private key involved. Three
// separate conditions close it; none implies the others:
//  1. Canonical encoding: y < p, point on curve, x recoverable, and
//     the sign bit consistent (x=0 requires sign bit 0). Rejects
//     non-canonical aliases of the same point.
//  2. Small-order rejection: [8]P != identity. Rejects torsion points
//     (including identity) even when canonically encoded.
//  3. Subgroup membership: [L]P == identity for prime subgroup order
//     L. Rejects mixed torsion+subgroup points that pass 1 and 2.
// Applied to the public key and to the signature's R component; S must
// additionally be canonical (0 <= S < L). PASS after these checks is
// still only consistency under the embedded key.

import (
	"fmt"
	"math/big"
)

var (
	edP, _ = new(big.Int).SetString("57896044618658097711785492504343953926634992332820282019728792003956564819949", 10) // 2^255-19
	edL, _ = new(big.Int).SetString("7237005577332262213973186563042994240857116359379907606001950938285454250989", 10)  // subgroup order
	edD    = func() *big.Int {                                                                                           // -121665/121666 mod p
		d := new(big.Int).ModInverse(big.NewInt(121666), edP)
		d.Mul(d, big.NewInt(-121665))
		return d.Mod(d, edP)
	}()
)

type edPoint struct{ x, y *big.Int }

func edIdentity() edPoint { return edPoint{big.NewInt(0), big.NewInt(1)} }
func (p edPoint) isIdentity() bool {
	return p.x.Sign() == 0 && p.y.Cmp(big.NewInt(1)) == 0
}

// decodePoint performs condition 1 (canonical encoding) only.
func decodePoint(enc []byte) (edPoint, error) {
	if len(enc) != 32 {
		return edPoint{}, fmt.Errorf("point encoding must be 32 bytes")
	}
	sign := enc[31] >> 7
	yb := make([]byte, 32)
	copy(yb, enc)
	yb[31] &^= 0x80
	// little-endian to big.Int
	for i, j := 0, 31; i < j; i, j = i+1, j-1 {
		yb[i], yb[j] = yb[j], yb[i]
	}
	y := new(big.Int).SetBytes(yb)
	if y.Cmp(edP) >= 0 {
		return edPoint{}, fmt.Errorf("non-canonical y >= p")
	}
	// x^2 = (y^2-1)/(d y^2+1)
	y2 := new(big.Int).Mod(new(big.Int).Mul(y, y), edP)
	num := new(big.Int).Mod(new(big.Int).Sub(y2, big.NewInt(1)), edP)
	den := new(big.Int).Mod(new(big.Int).Add(new(big.Int).Mul(edD, y2), big.NewInt(1)), edP)
	denInv := new(big.Int).ModInverse(den, edP)
	if denInv == nil {
		return edPoint{}, fmt.Errorf("point not on curve (no inverse)")
	}
	x2 := new(big.Int).Mod(new(big.Int).Mul(num, denInv), edP)
	x := edSqrt(x2)
	if x == nil {
		return edPoint{}, fmt.Errorf("point not on curve (x not recoverable)")
	}
	if x.Sign() == 0 && sign == 1 {
		return edPoint{}, fmt.Errorf("non-canonical sign bit for x=0")
	}
	if byte(x.Bit(0)) != sign {
		x = new(big.Int).Sub(edP, x)
	}
	return edPoint{x, y}, nil
}

// edSqrt returns sqrt(a) mod p (p = 5 mod 8), or nil if none.
func edSqrt(a *big.Int) *big.Int {
	exp := new(big.Int).Add(edP, big.NewInt(3))
	exp.Rsh(exp, 3) // (p+3)/8
	x := new(big.Int).Exp(a, exp, edP)
	x2 := new(big.Int).Mod(new(big.Int).Mul(x, x), edP)
	if x2.Cmp(a) == 0 {
		return x
	}
	// multiply by sqrt(-1) = 2^((p-1)/4)
	e := new(big.Int).Sub(edP, big.NewInt(1))
	e.Rsh(e, 2)
	i := new(big.Int).Exp(big.NewInt(2), e, edP)
	x.Mul(x, i).Mod(x, edP)
	x2.Mod(new(big.Int).Mul(x, x), edP)
	if x2.Cmp(a) == 0 {
		return x
	}
	return nil
}

func edAdd(p, q edPoint) edPoint {
	// a=-1 twisted Edwards addition
	x1x2 := new(big.Int).Mul(p.x, q.x)
	y1y2 := new(big.Int).Mul(p.y, q.y)
	dt := new(big.Int).Mul(edD, new(big.Int).Mul(x1x2, y1y2))
	dt.Mod(dt, edP)
	xNum := new(big.Int).Add(new(big.Int).Mul(p.x, q.y), new(big.Int).Mul(q.x, p.y))
	yNum := new(big.Int).Add(y1y2, x1x2) // y1y2 - a*x1x2, a=-1
	xDen := new(big.Int).ModInverse(new(big.Int).Mod(new(big.Int).Add(big.NewInt(1), dt), edP), edP)
	yDen := new(big.Int).ModInverse(new(big.Int).Mod(new(big.Int).Sub(big.NewInt(1), dt), edP), edP)
	return edPoint{
		new(big.Int).Mod(new(big.Int).Mul(xNum, xDen), edP),
		new(big.Int).Mod(new(big.Int).Mul(yNum, yDen), edP),
	}
}

func edScalarMult(p edPoint, n *big.Int) edPoint {
	r := edIdentity()
	for i := n.BitLen() - 1; i >= 0; i-- {
		r = edAdd(r, r)
		if n.Bit(i) == 1 {
			r = edAdd(r, p)
		}
	}
	return r
}

// pointChecks reports the three conditions separately.
type pointChecks struct {
	CanonicalEncoding bool
	NotSmallOrder     bool
	InPrimeSubgroup   bool
}

func checkPoint(enc []byte) pointChecks {
	p, err := decodePoint(enc)
	if err != nil {
		return pointChecks{}
	}
	c := pointChecks{CanonicalEncoding: true}
	c.NotSmallOrder = !edScalarMult(p, big.NewInt(8)).isIdentity()
	c.InPrimeSubgroup = edScalarMult(p, edL).isIdentity()
	return c
}

func (c pointChecks) ok() bool {
	return c.CanonicalEncoding && c.NotSmallOrder && c.InPrimeSubgroup
}

// strictKeyAndSigOK applies the three conditions to the public key and
// the signature R component, plus canonical S (0 <= S < L).
func strictKeyAndSigOK(pub, sig []byte) bool {
	if len(pub) != 32 || len(sig) != 64 {
		return false
	}
	if !checkPoint(pub).ok() || !checkPoint(sig[:32]).ok() {
		return false
	}
	sb := make([]byte, 32)
	copy(sb, sig[32:])
	for i, j := 0, 31; i < j; i, j = i+1, j-1 {
		sb[i], sb[j] = sb[j], sb[i]
	}
	s := new(big.Int).SetBytes(sb)
	return s.Cmp(edL) < 0
}
