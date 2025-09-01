package security

import (
	"encoding/json"
	"testing"

	"substack-pki/openapi-dona/pkg/keys"
)

func TestGenerateSignature(t *testing.T) {
	// Generate a test key pair
	keyPair, err := keys.GenerateRSAKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate test key pair: %v", err)
	}

	tests := []struct {
		name          string
		payload       string
		privateKeyPEM string
		expectError   bool
	}{
		{
			name:          "Valid payload and key",
			payload:       "test payload",
			privateKeyPEM: keyPair.PrivateKeyPEM,
			expectError:   false,
		},
		{
			name:          "Empty payload",
			payload:       "",
			privateKeyPEM: keyPair.PrivateKeyPEM,
			expectError:   false,
		},
		{
			name:          "Invalid PEM format",
			payload:       "test payload",
			privateKeyPEM: "invalid-pem-format",
			expectError:   true,
		},
		{
			name:          "Empty private key",
			payload:       "test payload",
			privateKeyPEM: "",
			expectError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			signature, err := GenerateSignature(tt.payload, tt.privateKeyPEM)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if signature == "" {
				t.Error("Generated signature is empty")
			}
		})
	}
}

func TestGenerateSignatureFromMap(t *testing.T) {
	keyPair, err := keys.GenerateRSAKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate test key pair: %v", err)
	}

	tests := []struct {
		name          string
		data          map[string]interface{}
		privateKeyPEM string
		expectError   bool
	}{
		{
			name: "Simple map",
			data: map[string]interface{}{
				"key1": "value1",
				"key2": "value2",
			},
			privateKeyPEM: keyPair.PrivateKeyPEM,
			expectError:   false,
		},
		{
			name:          "Empty map",
			data:          map[string]interface{}{},
			privateKeyPEM: keyPair.PrivateKeyPEM,
			expectError:   false,
		},
		{
			name: "Map with different types",
			data: map[string]interface{}{
				"string": "value",
				"number": 42,
				"bool":   true,
				"null":   nil,
			},
			privateKeyPEM: keyPair.PrivateKeyPEM,
			expectError:   false,
		},
		{
			name:          "Invalid private key",
			data:          map[string]interface{}{"key": "value"},
			privateKeyPEM: "invalid-key",
			expectError:   true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			signature, err := GenerateSignatureFromMap(tt.data, tt.privateKeyPEM)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got none")
				}
				return
			}

			if err != nil {
				t.Errorf("Unexpected error: %v", err)
				return
			}

			if signature == "" {
				t.Error("Generated signature is empty")
			}
		})
	}
}

func TestVerifySignature(t *testing.T) {
	keyPair, err := keys.GenerateRSAKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate test key pair: %v", err)
	}

	payload := "test payload for verification"
	signature, err := GenerateSignature(payload, keyPair.PrivateKeyPEM)
	if err != nil {
		t.Fatalf("Failed to generate test signature: %v", err)
	}

	tests := []struct {
		name         string
		payload      string
		signature    string
		publicKeyPEM string
		expected     bool
	}{
		{
			name:         "Valid signature",
			payload:      payload,
			signature:    signature,
			publicKeyPEM: keyPair.PublicKeyPEM,
			expected:     true,
		},
		{
			name:         "Invalid signature",
			payload:      payload,
			signature:    "invalid-signature",
			publicKeyPEM: keyPair.PublicKeyPEM,
			expected:     false,
		},
		{
			name:         "Modified payload",
			payload:      "modified payload",
			signature:    signature,
			publicKeyPEM: keyPair.PublicKeyPEM,
			expected:     false,
		},
		{
			name:         "Empty payload",
			payload:      "",
			signature:    signature,
			publicKeyPEM: keyPair.PublicKeyPEM,
			expected:     false,
		},
		{
			name:         "Invalid public key format",
			payload:      payload,
			signature:    signature,
			publicKeyPEM: "invalid-public-key",
			expected:     false,
		},
		{
			name:         "Empty public key",
			payload:      payload,
			signature:    signature,
			publicKeyPEM: "",
			expected:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := VerifySignature(tt.payload, tt.signature, tt.publicKeyPEM)
			if result != tt.expected {
				t.Errorf("Expected %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestSignatureRoundTrip(t *testing.T) {
	keyPair, err := keys.GenerateRSAKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate test key pair: %v", err)
	}

	payload := "test payload for round trip verification"

	// Generate signature
	signature, err := GenerateSignature(payload, keyPair.PrivateKeyPEM)
	if err != nil {
		t.Fatalf("Failed to generate signature: %v", err)
	}

	// Verify signature
	if !VerifySignature(payload, signature, keyPair.PublicKeyPEM) {
		t.Error("Signature verification failed for round trip test")
	}
}

func TestMapSignatureRoundTrip(t *testing.T) {
	keyPair, err := keys.GenerateRSAKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate test key pair: %v", err)
	}

	data := map[string]interface{}{
		"user_id":   12345,
		"action":    "login",
		"timestamp": "2024-01-01T00:00:00Z",
	}

	// Generate signature from map
	signature, err := GenerateSignatureFromMap(data, keyPair.PrivateKeyPEM)
	if err != nil {
		t.Fatalf("Failed to generate signature from map: %v", err)
	}

	// Convert map to JSON string for verification
	payloadBytes, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("Failed to marshal data: %v", err)
	}
	payload := string(payloadBytes)

	// Verify signature
	if !VerifySignature(payload, signature, keyPair.PublicKeyPEM) {
		t.Error("Signature verification failed for map round trip test")
	}
}

func TestStringPayloadSignatureRoundTrip(t *testing.T) {
	keyPair, err := keys.GenerateRSAKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate test key pair: %v", err)
	}

	data := map[string]interface{}{
		"user_id":   12345,
		"action":    "login",
		"timestamp": "2024-01-01T00:00:00Z",
	}

	payloadBytes, err := json.Marshal(data)
	if err != nil {
		t.Fatalf("Failed to marshal data: %v", err)
	}
	payload := string(payloadBytes)

	// Generate signature from map
	signature, err := GenerateSignature(payload, keyPair.PrivateKeyPEM)
	if err != nil {
		t.Fatalf("Failed to generate signature: %v", err)
	}

	// Verify signature
	if !VerifySignature(payload, signature, keyPair.PublicKeyPEM) {
		t.Error("Signature verification failed for string payload round trip test")
	}
}

func TestSignatureConsistency(t *testing.T) {
	keyPair, err := keys.GenerateRSAKeyPair()
	if err != nil {
		t.Fatalf("Failed to generate test key pair: %v", err)
	}

	payload := "test payload for consistency"

	// Generate signature multiple times
	signature1, err := GenerateSignature(payload, keyPair.PrivateKeyPEM)
	if err != nil {
		t.Fatalf("Failed to generate first signature: %v", err)
	}

	signature2, err := GenerateSignature(payload, keyPair.PrivateKeyPEM)
	if err != nil {
		t.Fatalf("Failed to generate second signature: %v", err)
	}

	// Signatures should be consistent (same input, same key)
	if signature1 != signature2 {
		t.Error("Signatures are not consistent for same input and key")
	}
}
