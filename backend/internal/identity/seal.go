package identity

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"
)

// SealValue mengenkripsi data pribadi selain NIK (mis. nomor rekening, pekerjaan 2-6) dengan kunci enkripsi yang sama
// tetapi AAD bertujuan berbeda ("<purpose>|org|versi"), sehingga ciphertext tidak bisa dipertukarkan dengan NIK atau
// tujuan lain maupun dipindah antar organisasi.
func (k Keys) SealValue(purpose string, plaintext []byte, orgID []byte) (ct, nonce []byte, keyVersion int, err error) {
	if purpose == "" || purpose == "nik" {
		return nil, nil, 0, errors.New("tujuan enkripsi wajib diisi dan tidak boleh \"nik\"")
	}
	block, err := aes.NewCipher(k.EncKey)
	if err != nil {
		return nil, nil, 0, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, 0, err
	}
	nonce = make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, nil, 0, err
	}
	return gcm.Seal(nil, nonce, plaintext, purposeAAD(purpose, orgID, k.EncVersion)), nonce, k.EncVersion, nil
}

// OpenValue membuka hasil SealValue dengan tujuan yang sama.
func (k Keys) OpenValue(purpose string, ct, nonce []byte, keyVersion int, orgID []byte) ([]byte, error) {
	if keyVersion != k.EncVersion {
		return nil, fmt.Errorf("kunci enkripsi versi %d tidak dimuat", keyVersion)
	}
	block, err := aes.NewCipher(k.EncKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	pt, err := gcm.Open(nil, nonce, ct, purposeAAD(purpose, orgID, keyVersion))
	if err != nil {
		return nil, errors.New("dekripsi data pribadi gagal")
	}
	return pt, nil
}

func purposeAAD(purpose string, orgID []byte, v int) []byte {
	return append(append([]byte(purpose+"|"), orgID...), byte(v))
}
