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
		return loadKeysFromFiles(privateKeyPath, publicKeyPath)
	}

	// Generate temporary keys for development
	return generateTempKeys()
}

func loadKeysFromFiles(privatePath, publicPath string) (*rsa.PrivateKey, *rsa.PublicKey, error) {
	privateKeyData, err := os.ReadFile(privatePath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read private key file: %w", err)
	}

	publicKeyData, err := os.ReadFile(publicPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read public key file: %w", err)
	}

	privateKey, err := security.ParseRSAPrivateKeyFromPEM(privateKeyData)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse private key: %w", err)
	}

	publicKey, err := security.ParseRSAPublicKeyFromPEM(publicKeyData)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse public key: %w", err)
	}

	return privateKey, publicKey, nil
}

func generateTempKeys() (*rsa.PrivateKey, *rsa.PublicKey, error) {
	// This is a placeholder - in production, always use proper key files
	log.Println("[WARN] Using temporary JWT keys - not suitable for production")
	return security.GenerateRSAKeyPair(2048)
}
