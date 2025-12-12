package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"

	"github.com/sness23/fathom/internal/config"
)

// KeyPair holds the agent's signing keys
type KeyPair struct {
	PublicKey  ed25519.PublicKey
	PrivateKey ed25519.PrivateKey
}

// GenerateKeyPair generates a new Ed25519 keypair
func GenerateKeyPair() (*KeyPair, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate keypair: %w", err)
	}

	return &KeyPair{
		PublicKey:  pub,
		PrivateKey: priv,
	}, nil
}

// SaveKeyPair saves the keypair to disk
func (kp *KeyPair) Save() error {
	keysDir, err := config.KeysDir()
	if err != nil {
		return err
	}

	if err := os.MkdirAll(keysDir, 0700); err != nil {
		return fmt.Errorf("failed to create keys directory: %w", err)
	}

	// Save private key
	privPath := filepath.Join(keysDir, "agent_private_key.pem")
	privPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "ED25519 PRIVATE KEY",
		Bytes: kp.PrivateKey,
	})
	if err := os.WriteFile(privPath, privPEM, 0600); err != nil {
		return fmt.Errorf("failed to write private key: %w", err)
	}

	// Save public key
	pubPath := filepath.Join(keysDir, "agent_public_key.pem")
	pubPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "ED25519 PUBLIC KEY",
		Bytes: kp.PublicKey,
	})
	if err := os.WriteFile(pubPath, pubPEM, 0644); err != nil {
		return fmt.Errorf("failed to write public key: %w", err)
	}

	return nil
}

// LoadKeyPair loads the keypair from disk
func LoadKeyPair() (*KeyPair, error) {
	keysDir, err := config.KeysDir()
	if err != nil {
		return nil, err
	}

	// Load private key
	privPath := filepath.Join(keysDir, "agent_private_key.pem")
	privPEM, err := os.ReadFile(privPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read private key: %w", err)
	}

	privBlock, _ := pem.Decode(privPEM)
	if privBlock == nil {
		return nil, fmt.Errorf("failed to decode private key PEM")
	}

	// Load public key
	pubPath := filepath.Join(keysDir, "agent_public_key.pem")
	pubPEM, err := os.ReadFile(pubPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read public key: %w", err)
	}

	pubBlock, _ := pem.Decode(pubPEM)
	if pubBlock == nil {
		return nil, fmt.Errorf("failed to decode public key PEM")
	}

	return &KeyPair{
		PublicKey:  ed25519.PublicKey(pubBlock.Bytes),
		PrivateKey: ed25519.PrivateKey(privBlock.Bytes),
	}, nil
}

// KeyPairExists checks if a keypair exists
func KeyPairExists() bool {
	keysDir, err := config.KeysDir()
	if err != nil {
		return false
	}

	privPath := filepath.Join(keysDir, "agent_private_key.pem")
	_, err = os.Stat(privPath)
	return err == nil
}

// Sign signs data with the private key
func (kp *KeyPair) Sign(data []byte) []byte {
	return ed25519.Sign(kp.PrivateKey, data)
}

// Verify verifies a signature
func (kp *KeyPair) Verify(data, signature []byte) bool {
	return ed25519.Verify(kp.PublicKey, data, signature)
}

// PublicKeyHex returns the public key as a hex string
func (kp *KeyPair) PublicKeyHex() string {
	return hex.EncodeToString(kp.PublicKey)
}

// SignatureBase64 signs data and returns base64-encoded signature
func (kp *KeyPair) SignatureBase64(data []byte) string {
	sig := kp.Sign(data)
	return base64.StdEncoding.EncodeToString(sig)
}

// HashData returns SHA-256 hash of data
func HashData(data []byte) []byte {
	h := sha256.Sum256(data)
	return h[:]
}

// HashDataHex returns SHA-256 hash as hex string
func HashDataHex(data []byte) string {
	return hex.EncodeToString(HashData(data))
}
