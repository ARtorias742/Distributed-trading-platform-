package security

import (
	"testing"
)

func TestAuthManager_EncryptDecrypt(t *testing.T) {
	am, err := NewAuthManager()
	if err != nil {
		t.Fatalf("NewAuthManager() failed: %v", err)
	}

	data := []byte("test message for encryption")
	
	ciphertext, err := am.Encrypt(data)
	if err != nil {
		t.Fatalf("Encrypt() failed: %v", err)
	}
	
	if len(ciphertext) <= len(data) {
		t.Errorf("Ciphertext should be longer than plaintext (includes IV)")
	}

	plaintext, err := am.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decrypt() failed: %v", err)
	}

	if string(plaintext) != string(data) {
		t.Errorf("Decrypted = %q, want %q", plaintext, data)
	}
}

func TestAuthManager_EncryptDecrypt_Large(t *testing.T) {
	am, err := NewAuthManager()
	if err != nil {
		t.Fatalf("NewAuthManager() failed: %v", err)
	}

	// 10 KB
	data := make([]byte, 10240)
	for i := range data {
		data[i] = byte(i % 256)
	}

	ciphertext, err := am.Encrypt(data)
	if err != nil {
		t.Fatalf("Encrypt() failed: %v", err)
	}

	plaintext, err := am.Decrypt(ciphertext)
	if err != nil {
		t.Fatalf("Decrypt() failed: %v", err)
	}

	for i, b := range plaintext {
		if b != data[i] {
			t.Errorf("Byte %d mismatch: got %d, want %d", i, b, data[i])
			break
		}
	}
}

func TestAuthManager_DifferentKeys(t *testing.T) {
	am1, _ := NewAuthManager()
	am2, _ := NewAuthManager()

	data := []byte("secret message")

	ciphertext1, _ := am1.Encrypt(data)
	
	// Decrypting with different key should fail
	_, err := am2.Decrypt(ciphertext1)
	if err == nil {
		t.Error("Decrypt with different key should fail")
	}
}

func TestGenerateECDSAKeys(t *testing.T) {
	priv1, pub1, err := GenerateECDSAKeys()
	if err != nil {
		t.Fatalf("GenerateECDSAKeys() failed: %v", err)
	}
	if priv1 == nil || pub1 == nil {
		t.Error("Keys should not be nil")
	}

	priv2, pub2, err := GenerateECDSAKeys()
	if err != nil {
		t.Fatalf("GenerateECDSAKeys() failed: %v", err)
	}

	// Keys should be different
	if priv1.D.Cmp(priv2.D) == 0 {
		t.Error("Private keys should be different")
	}
	if pub1.X.Cmp(pub2.X) == 0 && pub1.Y.Cmp(pub2.Y) == 0 {
		t.Error("Public keys should be different")
	}
}

func TestSignVerify(t *testing.T) {
	priv, pub, err := GenerateECDSAKeys()
	if err != nil {
		t.Fatalf("GenerateECDSAKeys() failed: %v", err)
	}

	message := []byte("test message for signing")
	
	sig, err := Sign(priv, message)
	if err != nil {
		t.Fatalf("Sign() failed: %v", err)
	}

	if !Verify(pub, message, sig) {
		t.Error("Verify() should return true for valid signature")
	}

	// Wrong message should fail
	if Verify(pub, []byte("wrong message"), sig) {
		t.Error("Verify() should return false for wrong message")
	}

	// Wrong key should fail
	priv2, pub2, _ := GenerateECDSAKeys()
	sig2, _ := Sign(priv2, message)
	if Verify(pub, message, sig2) {
		t.Error("Verify() should return false for signature from different key")
	}
}
