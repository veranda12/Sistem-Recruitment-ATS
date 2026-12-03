package identity

import (
	"bytes"
	"testing"
)

func TestSealValuePurposeAndOrgBound(t *testing.T) {
	k := testKeys()
	org, other := []byte("org-a"), []byte("org-b")
	ct, nonce, v, err := k.SealValue("onboarding", []byte(`{"bankAccount":"1234567890"}`), org)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(ct, []byte("1234567890")) {
		t.Fatal("ciphertext memuat plaintext")
	}
	pt, err := k.OpenValue("onboarding", ct, nonce, v, org)
	if err != nil || string(pt) != `{"bankAccount":"1234567890"}` {
		t.Fatalf("round trip gagal: %v %q", err, pt)
	}
	if _, err := k.OpenValue("nik", ct, nonce, v, org); err == nil {
		t.Fatal("tujuan berbeda harus gagal dibuka")
	}
	if _, err := k.OpenValue("onboarding", ct, nonce, v, other); err == nil {
		t.Fatal("organisasi berbeda harus gagal dibuka")
	}
	if _, err := k.OpenValue("onboarding", ct, nonce, v+1, org); err == nil {
		t.Fatal("versi kunci yang tidak dimuat harus ditolak")
	}
	// NIK yang disegel lewat Seal tidak dapat dibuka sebagai data onboarding (AAD berbeda).
	s, err := k.Seal("3201234567890123", org)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := k.OpenValue("onboarding", s.Ciphertext, s.Nonce, s.KeyVersion, org); err == nil {
		t.Fatal("ciphertext NIK tidak boleh terbuka sebagai data onboarding")
	}
	if _, _, _, err := k.SealValue("nik", []byte("x"), org); err == nil {
		t.Fatal("tujuan nik harus ditolak (AAD sama dengan NIK)")
	}
}
