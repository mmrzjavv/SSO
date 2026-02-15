package main

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"

	"crypto/rsa"
	"crypto/x509"
)

func main() {
	fmt.Println("🔐 Generating JWT Keys...")
	fmt.Println()

	// Create keys directory if it doesn't exist
	keysDir := "keys"
	if err := os.MkdirAll(keysDir, 0755); err != nil {
		fmt.Printf("❌ Failed to create keys directory: %v\n", err)
		os.Exit(1)
	}

	// Generate RSA private key (2048 bits)
	fmt.Println("📝 Generating RSA private key (2048 bits)...")
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		fmt.Printf("❌ Failed to generate private key: %v\n", err)
		os.Exit(1)
	}

	// Save private key
	privateKeyPath := filepath.Join(keysDir, "private.pem")
	privateKeyFile, err := os.Create(privateKeyPath)
	if err != nil {
		fmt.Printf("❌ Failed to create private key file: %v\n", err)
		os.Exit(1)
	}
	defer privateKeyFile.Close()

	privateKeyPEM := &pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKey),
	}

	if err := pem.Encode(privateKeyFile, privateKeyPEM); err != nil {
		fmt.Printf("❌ Failed to encode private key: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Private key saved to: %s\n", privateKeyPath)

	// Save public key in PKIX format (standard for JWT)
	publicKeyPath := filepath.Join(keysDir, "public.pem")
	publicKeyPKIX, err := x509.MarshalPKIXPublicKey(&privateKey.PublicKey)
	if err != nil {
		fmt.Printf("❌ Failed to marshal PKIX public key: %v\n", err)
		os.Exit(1)
	}

	publicKeyFile, err := os.Create(publicKeyPath)
	if err != nil {
		fmt.Printf("❌ Failed to create public key file: %v\n", err)
		os.Exit(1)
	}
	defer publicKeyFile.Close()

	publicKeyPEM := &pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: publicKeyPKIX,
	}

	if err := pem.Encode(publicKeyFile, publicKeyPEM); err != nil {
		fmt.Printf("❌ Failed to encode public key: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✅ Public key saved to: %s\n", publicKeyPath)

	// Generate encryption key for JWT claims
	fmt.Println()
	fmt.Println("🔐 Generating AES encryption key for JWT claims...")
	encryptionKey := make([]byte, 32) // AES-256
	if _, err := rand.Read(encryptionKey); err != nil {
		fmt.Printf("❌ Failed to generate encryption key: %v\n", err)
		os.Exit(1)
	}

	encryptionKeyBase64 := base64.RawURLEncoding.EncodeToString(encryptionKey)
	fmt.Printf("✅ Encryption key (base64): %s\n", encryptionKeyBase64)
	fmt.Println()
	fmt.Println("📋 Add this to your .env file:")
	fmt.Printf("JWT_ENCRYPTION_KEY=%s\n", encryptionKeyBase64)
	fmt.Println()
	fmt.Println("✅ All keys generated successfully!")
	fmt.Println()
	fmt.Println("📝 Next steps:")
	fmt.Printf("   1. Set JWT_PRIVATE_KEY_PATH=%s in your .env\n", privateKeyPath)
	fmt.Printf("   2. Set JWT_PUBLIC_KEY_PATH=%s in your .env\n", publicKeyPath)
	fmt.Printf("   3. Set JWT_ENCRYPTION_KEY=%s in your .env\n", encryptionKeyBase64)
}


