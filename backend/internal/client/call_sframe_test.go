package client

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestSFrameDecryptCapturedBB10Vector(t *testing.T) {
	chainKey, err := hex.DecodeString("a685673b5cef5b0f6fb976eac416918f5492ff401665f8fe82d03c3389457f3f")
	if err != nil {
		t.Fatal(err)
	}
	ring := newSFrameKeyRing()
	if err := ring.SetChainKey(1, chainKey); err != nil {
		t.Fatalf("SetChainKey: %v", err)
	}

	vectors := []struct {
		ctr    uint64
		ptLen  int
		hexPkt string
	}{
		{320, 111, "133ee0f56e2b2f7ea5b1efe0c94a1718af9499f664e1160597b4e33f0266abac8ca8b7ca7915985da9376f93af174074ffd1dbb3f52df3f37861965b4701f87517c3205e086e5ba33a505580612e169fc9e3eb354f3058178cba4861deba6375c6e5b66d105975e8b9bbdd625ee94a2cbf2c1f399e401e01c00204"},
		{321, 130, "01fabc7195cbc2428e67a71d1722e84e938388a4d385651322030d700d128e6606ebffbf3e2342d2690320a843c08b519ad7172a86cc0401728dbe8d51eb20c10606ebb1605ad2ce0362c6206af538c1d5d87471012e7bc86b2a7e84e7ca9a03c4b5e0e7652b3d1254b9be8d45a02038a75cd9653532726f45370f35837e595b1a0cec13e62387b486fe01c10204"},
		{322, 115, "dd1e88ee0b582e6a069350a72cf2eb533b7843544176090229ab280e2df879050f09ced79a4128ad0cb97821b2996a32859c0af44b93aec4122c658632eab873e2a122b4557bbb6e81018cfd6dd08a2d688ac4b0805cba3fca814879259d19f3ef640b0d87dcab528e090729aba395d08423b21bbaed776e65303a01c20204"},
		{323, 124, "8d7b5fb962eb06a495f17f0e21869dac98f2dcfaae505229516750647d55ee99218c04cbb87fe084751a8bd905d7e643a4cb397495e81bc9761b906fd2a0ce90c2d8884dcbb5e86094a6fa8cd3a05292a8aba1b2c73867ac3324b8b5f0c8bce96861b9069408c60136869558f45e654b4965edf64ca789f974b6451e7274070091a59a4e01c30204"},
	}

	for i, v := range vectors {
		pkt, err := hex.DecodeString(v.hexPkt)
		if err != nil {
			t.Fatal(err)
		}
		pt, kid, ctr, err := ring.DecryptFrame(pkt)
		if err != nil {
			t.Fatalf("vec[%d]: DecryptFrame failed: %v", i, err)
		}
		if kid != 1 || ctr != v.ctr {
			t.Fatalf("vec[%d]: got kid=%d ctr=%d, want kid=1 ctr=%d", i, kid, ctr, v.ctr)
		}
		if len(pt) != v.ptLen {
			t.Fatalf("vec[%d]: got pt_len=%d, want %d", i, len(pt), v.ptLen)
		}
		if pt[0] != 0x58 {
			t.Fatalf("vec[%d]: got Opus TOC 0x%02x, want 0x58", i, pt[0])
		}
	}
}

func TestSFrameRoundTripAndRatchet(t *testing.T) {
	chainKey, err := hex.DecodeString("a685673b5cef5b0f6fb976eac416918f5492ff401665f8fe82d03c3389457f3f")
	if err != nil {
		t.Fatal(err)
	}
	tx := newSFrameKeyRing()
	rx := newSFrameKeyRing()
	if err := tx.SetChainKey(1, chainKey); err != nil {
		t.Fatal(err)
	}
	if err := rx.SetChainKey(1, chainKey); err != nil {
		t.Fatal(err)
	}

	// Manually ratchet tx to kid=3 while rx holds only kid=1; rx must auto-ratchet.
	if err := tx.SetChainKey(2, tx.keys[1].nextChainKey[:]); err != nil {
		t.Fatal(err)
	}
	if err := tx.SetChainKey(3, tx.keys[2].nextChainKey[:]); err != nil {
		t.Fatal(err)
	}

	plain := []byte{0x58, 0x11, 0x22, 0x33, 0x44, 0x55}
	for _, tc := range []struct {
		kid uint64
		ctr uint64
	}{
		{1, 1},
		{1, 320},
		{2, 42},
		{3, 99999},
	} {
		enc, err := tx.EncryptFrame(plain, tc.kid, tc.ctr)
		if err != nil {
			t.Fatalf("EncryptFrame(%d,%d): %v", tc.kid, tc.ctr, err)
		}
		dec, kid, ctr, err := rx.DecryptFrame(enc)
		if err != nil {
			t.Fatalf("DecryptFrame(%d,%d): %v", tc.kid, tc.ctr, err)
		}
		if kid != tc.kid || ctr != tc.ctr || !bytes.Equal(dec, plain) {
			t.Fatalf("mismatch for (%d,%d): got (%d,%d) plain=%x", tc.kid, tc.ctr, kid, ctr, dec)
		}
	}

	// Tampering ciphertext, tag, or trailer must fail authentication.
	enc, err := tx.EncryptFrame(plain, 1, 7)
	if err != nil {
		t.Fatal(err)
	}
	for _, pos := range []int{0, len(enc) - 5, len(enc) - 2} {
		bad := append([]byte{}, enc...)
		bad[pos] ^= 0x01
		if _, _, _, err := rx.DecryptFrame(bad); err == nil {
			t.Fatalf("expected auth error when tampering byte %d", pos)
		}
	}
}
