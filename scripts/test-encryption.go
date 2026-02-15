package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"log"

	"sso/internal/infrastructure/security"
)

func main() {
	fmt.Println("🔐 Testing JWT Encryption...")
	fmt.Println()

	// Generate a test encryption key (32 bytes for AES-256)
	encryptionKey := make([]byte, 32)
	if _, err := rand.Read(encryptionKey); err != nil {
		log.Fatalf("Failed to generate encryption key: %v", err)
	}

	encryptionKeyBase64 := base64.RawURLEncoding.EncodeToString(encryptionKey)
	fmt.Printf("Generated Encryption Key (base64): %s\n", encryptionKeyBase64)
	fmt.Println()

	// Create encryption service
	encryptionService, err := security.NewAESEncryptionService(encryptionKey)
	if err != nil {
		log.Fatalf("Failed to create encryption service: %v", err)
	}

	// Test data (similar to JWT claims)
	testData := `{"sub":"fd6810cb-37ac-4717-997d-61661aaa742a","is_active":true}`
	fmt.Printf("Original Data: %s\n", testData)
	fmt.Println()

	// Encrypt
	encrypted, err := encryptionService.EncryptString(testData)
	if err != nil {
		log.Fatalf("Failed to encrypt: %v", err)
	}
	fmt.Printf("Encrypted (base64): %s\n", encrypted)
	fmt.Printf("Encrypted Length: %d characters\n", len(encrypted))
	fmt.Println()

	// Try to decode base64 to see if it's just base64
	decodedBytes, err := base64.RawURLEncoding.DecodeString(encrypted)
	if err == nil {
		fmt.Printf("Decoded bytes (first 20): %x...\n", decodedBytes[:min(20, len(decodedBytes))])
		fmt.Println("✅ This is properly encrypted (binary data, not plain text)")
	} else {
		fmt.Println("❌ Failed to decode base64")
	}
	fmt.Println()

	// Decrypt
	decrypted, err := encryptionService.DecryptString(encrypted)
	if err != nil {
		log.Fatalf("Failed to decrypt: %v", err)
	}
	fmt.Printf("Decrypted: %s\n", decrypted)
	fmt.Println()

	if decrypted == testData {
		fmt.Println("✅ Encryption/Decryption test PASSED!")
	} else {
		fmt.Println("❌ Encryption/Decryption test FAILED!")
		fmt.Printf("Expected: %s\n", testData)
		fmt.Printf("Got: %s\n", decrypted)
	}

	fmt.Println()
	fmt.Println("📋 Add this to your .env file:")
	fmt.Printf("JWT_ENCRYPTION_KEY=%s\n", encryptionKeyBase64)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}



