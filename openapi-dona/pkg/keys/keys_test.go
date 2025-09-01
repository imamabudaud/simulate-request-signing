package keys

import (
	"strings"
	"testing"
)

func TestGenerateRSAKeyPair(t *testing.T) {
	keyPair, err := GenerateRSAKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate key pair: %v", err)
	}

	// Check that both keys are not empty
	if keyPair.PrivateKeyPEM == "" {
		t.Error("Private key PEM is empty")
	}
	if keyPair.PublicKeyPEM == "" {
		t.Error("Public key PEM is empty")
	}

	// Check that keys are in PEM format
	if !strings.Contains(keyPair.PrivateKeyPEM, "-----BEGIN PRIVATE KEY-----") {
		t.Error("Private key is not in PEM format")
	}
	if !strings.Contains(keyPair.PublicKeyPEM, "-----BEGIN PUBLIC KEY-----") {
		t.Error("Public key is not in PEM format")
	}

	// Check that keys are different
	if keyPair.PrivateKeyPEM == keyPair.PublicKeyPEM {
		t.Error("Private and public keys are identical")
	}
}

func TestGenerateRSAKeyPairWithCustomSize(t *testing.T) {
	// Test with valid key size
	keyPair, err := GenerateRSAKeyPairWithCustomSize(1024)
	if err != nil {
		t.Fatalf("Failed to generate 1024-bit key pair: %v", err)
	}

	if keyPair.PrivateKeyPEM == "" || keyPair.PublicKeyPEM == "" {
		t.Error("Generated keys are empty")
	}

	// Test with invalid key size
	_, err = GenerateRSAKeyPairWithCustomSize(512)
	if err == nil {
		t.Error("Expected error for invalid key size 512")
	}

	_, err = GenerateRSAKeyPairWithCustomSize(8192)
	if err == nil {
		t.Error("Expected error for invalid key size 8192")
	}
}
