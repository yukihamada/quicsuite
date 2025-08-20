package crypto

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/flynn/noise"
)

// NoiseIKPSK2Config contains configuration for Noise IKpsk2 protocol
type NoiseIKPSK2Config struct {
	LocalStaticKey    []byte
	RemoteStaticKey   []byte
	PreSharedKey      []byte
	PairingExpiration time.Duration
}

// PairingInfo contains information for QR code pairing
type PairingInfo struct {
	ID               string `json:"id"`
	EphemeralKey     string `json:"epk"`
	Nonce            string `json:"nonce"`
	ServerPublicKey  string `json:"spk"`
	PreSharedKey     string `json:"psk"`
	ExpiresAt        int64  `json:"exp"`
	SignalingURL     string `json:"url,omitempty"`
}

// NoiseManager manages Noise protocol handshakes
type NoiseManager struct {
	config           *NoiseIKPSK2Config
	pendingPairings  map[string]*pendingPairing
	mu               sync.RWMutex
	cipherSuite      noise.CipherSuite
}

type pendingPairing struct {
	info      *PairingInfo
	psk       []byte
	expiresAt time.Time
}

// NewNoiseManager creates a new Noise protocol manager
func NewNoiseManager(staticKey []byte) *NoiseManager {
	return &NoiseManager{
		config: &NoiseIKPSK2Config{
			LocalStaticKey:    staticKey,
			PairingExpiration: 30 * time.Second,
		},
		pendingPairings: make(map[string]*pendingPairing),
		cipherSuite:     noise.NewCipherSuite(noise.DH25519, noise.CipherChaChaPoly, noise.HashBLAKE2b),
	}
}

// BeginPairing initiates a new pairing session
func (nm *NoiseManager) BeginPairing() (*PairingInfo, error) {
	nm.mu.Lock()
	defer nm.mu.Unlock()

	// Generate pairing ID
	idBytes := make([]byte, 16)
	if _, err := rand.Read(idBytes); err != nil {
		return nil, fmt.Errorf("failed to generate pairing ID: %w", err)
	}
	pairingID := base64.URLEncoding.EncodeToString(idBytes)

	// Generate ephemeral key for this pairing
	ephemeralKey := nm.cipherSuite.GenerateKeypair(rand.Reader)
	
	// Generate one-time PSK
	psk := make([]byte, 32)
	if _, err := rand.Read(psk); err != nil {
		return nil, fmt.Errorf("failed to generate PSK: %w", err)
	}

	// Generate nonce
	nonce := make([]byte, 16)
	if _, err := rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	// Create pairing info
	expiresAt := time.Now().Add(nm.config.PairingExpiration)
	info := &PairingInfo{
		ID:              pairingID,
		EphemeralKey:    base64.URLEncoding.EncodeToString(ephemeralKey.Public),
		Nonce:           base64.URLEncoding.EncodeToString(nonce),
		ServerPublicKey: base64.URLEncoding.EncodeToString(nm.config.LocalStaticKey[32:]), // Ed25519 public key
		PreSharedKey:    base64.URLEncoding.EncodeToString(psk),
		ExpiresAt:       expiresAt.Unix(),
	}

	// Store pending pairing
	nm.pendingPairings[pairingID] = &pendingPairing{
		info:      info,
		psk:       psk,
		expiresAt: expiresAt,
	}

	// Clean up expired pairings
	nm.cleanupExpiredPairings()

	return info, nil
}

// CreateHandshakeState creates a Noise handshake state for the server (responder)
func (nm *NoiseManager) CreateHandshakeState(pairingID string, isInitiator bool) (*noise.HandshakeState, error) {
	nm.mu.RLock()
	pairing, exists := nm.pendingPairings[pairingID]
	nm.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("pairing not found or expired")
	}

	if time.Now().After(pairing.expiresAt) {
		nm.mu.Lock()
		delete(nm.pendingPairings, pairingID)
		nm.mu.Unlock()
		return nil, fmt.Errorf("pairing expired")
	}

	// Create Noise configuration
	config := noise.Config{
		CipherSuite:   nm.cipherSuite,
		Pattern:       noise.HandshakeIKpsk2,
		Initiator:     isInitiator,
		StaticKeypair: nm.cipherSuite.GenerateKeypair(nil), // Will be set below
		PresharedKey:  pairing.psk,
		PresharedKeyPlacement: 2, // psk2
	}

	// Set static key
	if len(nm.config.LocalStaticKey) >= 32 {
		copy(config.StaticKeypair.Private[:], nm.config.LocalStaticKey[:32])
		copy(config.StaticKeypair.Public[:], nm.config.LocalStaticKey[32:])
	}

	// Set remote static key if known (for initiator)
	if isInitiator && nm.config.RemoteStaticKey != nil {
		config.PeerStatic = nm.config.RemoteStaticKey
	}

	// Build handshake state
	hs, err := noise.NewHandshakeState(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create handshake state: %w", err)
	}

	return hs, nil
}

// CompletePairing completes the pairing process and returns the cipher states
func (nm *NoiseManager) CompletePairing(pairingID string, handshakeData []byte) (*noise.CipherState, *noise.CipherState, error) {
	// Get handshake state
	hs, err := nm.CreateHandshakeState(pairingID, false)
	if err != nil {
		return nil, nil, err
	}

	// Process handshake message
	payload, err := hs.ReadMessage(nil, handshakeData)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read handshake message: %w", err)
	}

	// Write response if needed
	if !hs.MessageIndex() {
		response, err := hs.WriteMessage(nil, payload)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to write handshake response: %w", err)
		}
		// In real implementation, send response back to initiator
		_ = response
	}

	// Get cipher states
	send, recv, err := hs.CipherStates()
	if err != nil {
		return nil, nil, fmt.Errorf("handshake not complete: %w", err)
	}

	// Clean up pairing
	nm.mu.Lock()
	delete(nm.pendingPairings, pairingID)
	nm.mu.Unlock()

	return send, recv, nil
}

// GenerateQRCode generates a QR code URI for pairing
func (nm *NoiseManager) GenerateQRCode(info *PairingInfo) (string, error) {
	// Create pairing URI
	data, err := json.Marshal(info)
	if err != nil {
		return "", fmt.Errorf("failed to marshal pairing info: %w", err)
	}

	// Create QR URI with custom scheme
	qrURI := fmt.Sprintf("qp://pair?data=%s", base64.URLEncoding.EncodeToString(data))

	return qrURI, nil
}

// ParseQRCode parses a QR code URI and returns pairing info
func ParseQRCode(qrURI string) (*PairingInfo, error) {
	// Parse URI
	if len(qrURI) < 14 || qrURI[:11] != "qp://pair?" {
		return nil, fmt.Errorf("invalid QR code format")
	}

	// Extract data parameter
	dataStart := qrURI[11:]
	if len(dataStart) < 6 || dataStart[:5] != "data=" {
		return nil, fmt.Errorf("missing data parameter")
	}

	// Decode base64 data
	data, err := base64.URLEncoding.DecodeString(dataStart[5:])
	if err != nil {
		return nil, fmt.Errorf("failed to decode QR data: %w", err)
	}

	// Unmarshal pairing info
	var info PairingInfo
	if err := json.Unmarshal(data, &info); err != nil {
		return nil, fmt.Errorf("failed to parse pairing info: %w", err)
	}

	// Validate expiration
	if time.Now().Unix() > info.ExpiresAt {
		return nil, fmt.Errorf("pairing code expired")
	}

	return &info, nil
}

// cleanupExpiredPairings removes expired pairing sessions
func (nm *NoiseManager) cleanupExpiredPairings() {
	now := time.Now()
	for id, pairing := range nm.pendingPairings {
		if now.After(pairing.expiresAt) {
			delete(nm.pendingPairings, id)
		}
	}
}

// EncryptMessage encrypts a message using the cipher state
func EncryptMessage(cs *noise.CipherState, plaintext []byte) ([]byte, error) {
	return cs.Encrypt(nil, nil, plaintext)
}

// DecryptMessage decrypts a message using the cipher state
func DecryptMessage(cs *noise.CipherState, ciphertext []byte) ([]byte, error) {
	return cs.Decrypt(nil, nil, ciphertext)
}