package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"io"

	"github.com/keybase/go-keychain"
	"golang.org/x/crypto/hkdf"
)

const (
	// Keychain service name
	KeychainService = "com.quicsuite.app"
	
	// Key derivation contexts
	QuicPairContext  = "qp"
	QUIVerContext    = "qv"
	
	// Key labels
	RootKeyLabel     = "root-identity"
	RecoveryKeyLabel = "recovery-code"
)

// KeyStore manages cryptographic keys using macOS Keychain
type KeyStore struct {
	service string
}

// NewKeyStore creates a new keystore instance
func NewKeyStore() *KeyStore {
	return &KeyStore{
		service: KeychainService,
	}
}

// GenerateRootIdentity generates a new root identity key
func (ks *KeyStore) GenerateRootIdentity() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to generate Ed25519 key: %w", err)
	}

	// Store in keychain
	item := keychain.NewItem()
	item.SetSecClass(keychain.SecClassGenericPassword)
	item.SetService(ks.service)
	item.SetAccount(RootKeyLabel)
	item.SetLabel("QuicSuite Root Identity")
	item.SetData(priv)
	item.SetSynchronizable(keychain.SynchronizableNo)
	item.SetAccessible(keychain.AccessibleWhenUnlockedThisDeviceOnly)

	if err := keychain.AddItem(item); err != nil {
		return nil, nil, fmt.Errorf("failed to store key in keychain: %w", err)
	}

	return pub, priv, nil
}

// LoadRootIdentity loads the root identity key from keychain
func (ks *KeyStore) LoadRootIdentity() (ed25519.PublicKey, ed25519.PrivateKey, error) {
	query := keychain.NewItem()
	query.SetSecClass(keychain.SecClassGenericPassword)
	query.SetService(ks.service)
	query.SetAccount(RootKeyLabel)
	query.SetMatchLimit(keychain.MatchLimitOne)
	query.SetReturnData(true)

	results, err := keychain.QueryItem(query)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to query keychain: %w", err)
	}

	if len(results) == 0 {
		return nil, nil, fmt.Errorf("root identity not found")
	}

	priv := ed25519.PrivateKey(results[0].Data)
	pub := priv.Public().(ed25519.PublicKey)

	return pub, priv, nil
}

// DeriveAppKey derives an application-specific key using HKDF
func DeriveAppKey(rootKey ed25519.PrivateKey, context string) (ed25519.PublicKey, ed25519.PrivateKey, error) {
	// Use HKDF to derive app-specific key material
	hkdfReader := hkdf.New(sha256.New, rootKey.Seed(), nil, []byte(context))
	
	// Generate new seed for derived key
	seed := make([]byte, ed25519.SeedSize)
	if _, err := io.ReadFull(hkdfReader, seed); err != nil {
		return nil, nil, fmt.Errorf("failed to derive seed: %w", err)
	}

	// Generate Ed25519 key from derived seed
	priv := ed25519.NewKeyFromSeed(seed)
	pub := priv.Public().(ed25519.PublicKey)

	return pub, priv, nil
}

// GenerateRecoveryCode generates a recovery code for key backup
func (ks *KeyStore) GenerateRecoveryCode(rootKey ed25519.PrivateKey) (string, error) {
	// Derive recovery key material
	hkdfReader := hkdf.New(sha256.New, rootKey.Seed(), nil, []byte("recovery"))
	
	// Generate 32-byte recovery key
	recoveryKey := make([]byte, 32)
	if _, err := io.ReadFull(hkdfReader, recoveryKey); err != nil {
		return "", fmt.Errorf("failed to derive recovery key: %w", err)
	}

	// Encode as base64 for user display
	recoveryCode := base64.URLEncoding.EncodeToString(recoveryKey)

	// Store recovery code hash in keychain for verification
	recoveryHash := sha256.Sum256(recoveryKey)
	
	item := keychain.NewItem()
	item.SetSecClass(keychain.SecClassGenericPassword)
	item.SetService(ks.service)
	item.SetAccount(RecoveryKeyLabel)
	item.SetLabel("QuicSuite Recovery Code Hash")
	item.SetData(recoveryHash[:])
	item.SetSynchronizable(keychain.SynchronizableNo)
	item.SetAccessible(keychain.AccessibleWhenUnlockedThisDeviceOnly)

	if err := keychain.AddItem(item); err != nil {
		// Try to update if already exists
		if err == keychain.ErrorDuplicateItem {
			if err := keychain.UpdateItem(item, item); err != nil {
				return "", fmt.Errorf("failed to update recovery code: %w", err)
			}
		} else {
			return "", fmt.Errorf("failed to store recovery code: %w", err)
		}
	}

	return recoveryCode, nil
}

// VerifyRecoveryCode verifies a recovery code
func (ks *KeyStore) VerifyRecoveryCode(code string) (bool, error) {
	// Decode recovery code
	recoveryKey, err := base64.URLEncoding.DecodeString(code)
	if err != nil {
		return false, fmt.Errorf("invalid recovery code format: %w", err)
	}

	// Load stored hash
	query := keychain.NewItem()
	query.SetSecClass(keychain.SecClassGenericPassword)
	query.SetService(ks.service)
	query.SetAccount(RecoveryKeyLabel)
	query.SetMatchLimit(keychain.MatchLimitOne)
	query.SetReturnData(true)

	results, err := keychain.QueryItem(query)
	if err != nil {
		return false, fmt.Errorf("failed to query keychain: %w", err)
	}

	if len(results) == 0 {
		return false, fmt.Errorf("recovery code not found")
	}

	// Compute hash of provided code
	providedHash := sha256.Sum256(recoveryKey)

	// Compare hashes
	storedHash := results[0].Data
	if len(storedHash) != len(providedHash) {
		return false, nil
	}

	for i := range storedHash {
		if storedHash[i] != providedHash[i] {
			return false, nil
		}
	}

	return true, nil
}

// DeleteRootIdentity removes the root identity from keychain
func (ks *KeyStore) DeleteRootIdentity() error {
	item := keychain.NewItem()
	item.SetSecClass(keychain.SecClassGenericPassword)
	item.SetService(ks.service)
	item.SetAccount(RootKeyLabel)

	if err := keychain.DeleteItem(item); err != nil && err != keychain.ErrorItemNotFound {
		return fmt.Errorf("failed to delete root identity: %w", err)
	}

	// Also delete recovery code
	item.SetAccount(RecoveryKeyLabel)
	if err := keychain.DeleteItem(item); err != nil && err != keychain.ErrorItemNotFound {
		return fmt.Errorf("failed to delete recovery code: %w", err)
	}

	return nil
}