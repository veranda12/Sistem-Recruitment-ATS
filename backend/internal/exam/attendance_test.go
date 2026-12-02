package exam

import (
	"bytes"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestCardCode(t *testing.T) {
	key := bytes.Repeat([]byte{7}, 32)
	a, b := uuid.New(), uuid.New()
	ca := cardCode(key, a)
	if len(ca) != 12 || ca != cardCode(key, a) || ca == cardCode(key, b) {
		t.Fatalf("kode kartu: %q", ca)
	}
	if ca == cardCode(bytes.Repeat([]byte{8}, 32), a) {
		t.Fatal("kode tidak bergantung pada kunci")
	}
	f := FormatCard(ca)
	if len(f) != 14 || f[4] != '-' || f[9] != '-' || normalizeCard(f) != ca || normalizeCard(strings.ToLower(f)) != ca || normalizeCard(" "+f+"\n") != ca {
		t.Fatalf("format/normalisasi: %q", f)
	}
	if normalizeCard("0189-!!") != "" {
		t.Fatal("karakter di luar alfabet base32 harus dibuang")
	}
}
