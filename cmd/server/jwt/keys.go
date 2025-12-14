package jwt

import (
	"fmt"
	"log"
	"os"

	"crypto/rsa"

	"sso/internal/infrastructure/security"
)

// LoadKeys loads RSA keys from files or generates temporary keys
func LoadKeys(privateKeyPath, publicKeyPath string) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	if privateKeyPath != "" && publicKeyPath != "" {
		log.Printf("[INFO] Loading JWT keys from files: private=%s, public=%s", privateKeyPath, publicKeyPath)
		return loadKeysFromFiles(privateKeyPath, publicKeyPath)
	}

	log.Printf("[WARN] JWT key paths not provided, generating temporary keys (not suitable for production)")
	return generateTempKeys()
}

// loadKeysFromFiles loads RSA keys from PEM files
func loadKeysFromFiles(privatePath, publicPath string) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	log.Printf("[INFO] Reading private key file: %s", privatePath)
	privateKeyData, err := os.ReadFile(privatePath)
	if err != nil {
		log.Printf("[ERROR] Failed to read private key file: %v", err)
		return nil, nil, fmt.Errorf("failed to read private key file: %w", err)
	}
	log.Printf("[INFO] Private key file read successfully")

	log.Printf("[INFO] Reading public key file: %s", publicPath)
	publicKeyData, err := os.ReadFile(publicPath)
	if err != nil {
		log.Printf("[ERROR] Failed to read public key file: %v", err)
		return nil, nil, fmt.Errorf("failed to read public key file: %w", err)
	}
	log.Printf("[INFO] Public key file read successfully")

	log.Printf("[INFO] Parsing private key...")
	privateKey, err := security.ParseRSAPrivateKeyFromPEM(privateKeyData)
	if err != nil {
		log.Printf("[ERROR] Failed to parse private key: %v", err)
		return nil, nil, fmt.Errorf("failed to parse private key: %w", err)
	}
	log.Printf("[INFO] Private key parsed successfully")

	log.Printf("[INFO] Parsing public key...")
	publicKey, err := security.ParseRSAPublicKeyFromPEM(publicKeyData)
	if err != nil {
		log.Printf("[ERROR] Failed to parse public key: %v", err)
		return nil, nil, fmt.Errorf("failed to parse public key: %w", err)
	}
	log.Printf("[INFO] Public key parsed successfully")
	log.Printf("[INFO] JWT keys loaded and parsed successfully")

	return privateKey, publicKey, nil
}

// generateTempKeys generates temporary RSA key pair for development
func generateTempKeys() (*rsa.PrivateKey, *rsa.PublicKey, error) {
	log.Println("[WARN] Using temporary JWT keys - not suitable for production")
	log.Printf("[INFO] Generating temporary RSA key pair (2048 bits)...")
	privateKey, publicKey, err := security.GenerateRSAKeyPair(2048)
	if err != nil {
		log.Printf("[ERROR] Failed to generate temporary keys: %v", err)
		return nil, nil, err
	}
	log.Printf("[INFO] Temporary RSA key pair generated successfully")
	return privateKey, publicKey, nil
}
