package utils

import (
	"bytes"
	"encoding/base64"
	"testing"
)

func TestGetKey(t *testing.T) {
	key := GetKey()
	if len(key) != 32 {
		t.Errorf("GetKey test failed, expected length[32], got[%d]", len(key))
	}

	key2 := GetKey()
	if !bytes.Equal(key, key2) {
		t.Error("GetKey test failed, expected deterministic key across calls")
	}

	if bytes.Equal(key, make([]byte, 32)) {
		t.Error("GetKey test failed, expected non-zero key material")
	}
}

func TestEncryptDecrypt_roundTrip(t *testing.T) {
	key := GetKey()
	plaintext := "sensitive-config-value"

	encrypted, err := Encrypt(key, plaintext)
	if err != nil {
		t.Errorf("Encrypt test failed, unexpected error[%s]", err.Error())
		return
	}
	if encrypted == "" {
		t.Error("Encrypt test failed, expected non-empty ciphertext")
	}
	if encrypted == plaintext {
		t.Error("Encrypt test failed, ciphertext matched plaintext")
	}

	if _, err := base64.URLEncoding.DecodeString(encrypted); err != nil {
		t.Errorf("Encrypt test failed, expected URL-safe base64, got decode error[%s]", err.Error())
	}

	decrypted, err := Decrypt(key, encrypted)
	if err != nil {
		t.Errorf("Decrypt test failed, unexpected error[%s]", err.Error())
		return
	}
	if decrypted != plaintext {
		t.Errorf("Decrypt test failed, expected[%s], got[%s]", plaintext, decrypted)
	}
}

func TestEncrypt_usesUniqueIV(t *testing.T) {
	key := GetKey()
	plaintext := "same-input"

	first, err := Encrypt(key, plaintext)
	if err != nil {
		t.Errorf("Encrypt test failed, unexpected error[%s]", err.Error())
		return
	}
	second, err := Encrypt(key, plaintext)
	if err != nil {
		t.Errorf("Encrypt test failed, unexpected error[%s]", err.Error())
		return
	}

	if first == second {
		t.Error("Encrypt test failed, expected different ciphertext for repeated encrypts")
	}

	firstPlain, err := Decrypt(key, first)
	if err != nil {
		t.Errorf("Decrypt test failed, unexpected error[%s]", err.Error())
		return
	}
	secondPlain, err := Decrypt(key, second)
	if err != nil {
		t.Errorf("Decrypt test failed, unexpected error[%s]", err.Error())
		return
	}
	if firstPlain != plaintext || secondPlain != plaintext {
		t.Error("Encrypt test failed, both ciphertexts should decrypt to the original plaintext")
	}
}

func TestEncryptDecrypt_emptyString(t *testing.T) {
	key := GetKey()
	encrypted, err := Encrypt(key, "")
	if err != nil {
		t.Errorf("Encrypt empty string test failed, unexpected error[%s]", err.Error())
		return
	}
	decrypted, err := Decrypt(key, encrypted)
	if err != nil {
		t.Errorf("Decrypt empty string test failed, unexpected error[%s]", err.Error())
		return
	}
	if decrypted != "" {
		t.Errorf("Encrypt/Decrypt empty string test failed, expected empty, got[%s]", decrypted)
	}
}

func TestGenerateRandomBytes(t *testing.T) {
	result, err := GenerateRandomBytes(16)
	if err != nil {
		t.Errorf("GenerateRandomBytes test failed, unexpected error[%s]", err.Error())
	}
	if len(result) != 16 {
		t.Errorf("GenerateRandomBytes test failed, expected length[16], got[%d]", len(result))
	}

	other, err := GenerateRandomBytes(16)
	if err != nil {
		t.Errorf("GenerateRandomBytes test failed, unexpected error[%s]", err.Error())
	}
	if bytes.Equal(result, other) {
		t.Error("GenerateRandomBytes test failed, expected unique values across calls")
	}
}

func TestGenerateRandomBytes_zeroLength(t *testing.T) {
	result, err := GenerateRandomBytes(0)
	if err != nil {
		t.Errorf("GenerateRandomBytes zero length test failed, unexpected error[%s]", err.Error())
	}
	if len(result) != 0 {
		t.Errorf("GenerateRandomBytes zero length test failed, expected length[0], got[%d]", len(result))
	}
}

func TestGenerateKey(t *testing.T) {
	result, err := GenerateKey(24)
	if err != nil {
		t.Errorf("GenerateKey test failed, unexpected error[%s]", err.Error())
	}
	if len(result) != 24 {
		t.Errorf("GenerateKey test failed, expected length[24], got[%d]", len(result))
	}
}

func TestEncrypt_invalidKeyReturnsError(t *testing.T) {
	_, err := Encrypt([]byte("too-short"), "value")
	if err == nil {
		t.Error("Encrypt invalid key test failed, expected error")
	}
}

func TestDecrypt_shortCiphertextReturnsError(t *testing.T) {
	_, err := Decrypt(GetKey(), base64.URLEncoding.EncodeToString([]byte("short")))
	if err == nil {
		t.Error("Decrypt short ciphertext test failed, expected error")
	}
}

func TestDecrypt_invalidBase64ReturnsError(t *testing.T) {
	_, err := Decrypt(GetKey(), "!!!not-base64!!!")
	if err == nil {
		t.Error("Decrypt invalid base64 test failed, expected error")
	}
}

func TestDecrypt_invalidKeyReturnsError(t *testing.T) {
	encrypted, err := Encrypt(GetKey(), "value")
	if err != nil {
		t.Errorf("Encrypt setup failed, unexpected error[%s]", err.Error())
		return
	}
	_, err = Decrypt([]byte("too-short"), encrypted)
	if err == nil {
		t.Error("Decrypt invalid key test failed, expected error")
	}
}
