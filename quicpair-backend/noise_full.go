package main

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"sync"

	"github.com/flynn/noise"
	"golang.org/x/crypto/blake2b"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/curve25519"
)

// NoiseIKProtocol implements the full Noise IK protocol
type NoiseIKProtocol struct {
	mu              sync.RWMutex
	staticPrivate   noise.DHKey
	staticPublic    []byte
	sessions        map[string]*NoiseIKSession
	cipherSuite     noise.CipherSuite
	handshakeState  *noise.HandshakeState
}

// NoiseIKSession represents an active Noise session
type NoiseIKSession struct {
	mu             sync.Mutex
	handshakeState *noise.HandshakeState
	sendCipher     *noise.CipherState
	recvCipher     *noise.CipherState
	isComplete     bool
	remoteStatic   []byte
}

// NewNoiseIKProtocol creates a new Noise IK protocol instance
func NewNoiseIKProtocol() (*NoiseIKProtocol, error) {
	// Generate static key pair
	staticPrivate, err := noise.DH25519.GenerateKeypair(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("failed to generate keypair: %w", err)
	}

	cipherSuite := noise.NewCipherSuite(
		noise.DH25519,
		noise.CipherChaChaPoly,
		noise.HashBLAKE2b,
	)

	return &NoiseIKProtocol{
		staticPrivate: staticPrivate,
		staticPublic:  staticPrivate.Public,
		sessions:      make(map[string]*NoiseIKSession),
		cipherSuite:   cipherSuite,
	}, nil
}

// GetPublicKey returns the base64 encoded public key
func (n *NoiseIKProtocol) GetPublicKey() string {
	n.mu.RLock()
	defer n.mu.RUnlock()
	return base64.StdEncoding.EncodeToString(n.staticPublic)
}

// CreateResponderSession creates a new responder session for Noise IK
func (n *NoiseIKProtocol) CreateResponderSession(sessionID string) (*NoiseIKSession, error) {
	n.mu.Lock()
	defer n.mu.Unlock()

	// Configure responder handshake state
	config := noise.Config{
		CipherSuite: n.cipherSuite,
		Pattern:     noise.HandshakeIK,
		Responder:   true,
		StaticKeypair: noise.DHKey{
			Private: n.staticPrivate.Private,
			Public:  n.staticPrivate.Public,
		},
	}

	handshakeState, err := noise.NewHandshakeState(config)
	if err != nil {
		return nil, fmt.Errorf("failed to create handshake state: %w", err)
	}

	session := &NoiseIKSession{
		handshakeState: handshakeState,
		isComplete:     false,
	}

	n.sessions[sessionID] = session
	return session, nil
}

// ProcessHandshakeMessage processes an incoming handshake message
func (n *NoiseIKProtocol) ProcessHandshakeMessage(sessionID string, message []byte) ([]byte, error) {
	n.mu.RLock()
	session, exists := n.sessions[sessionID]
	n.mu.RUnlock()

	if !exists {
		// Create new responder session
		var err error
		session, err = n.CreateResponderSession(sessionID)
		if err != nil {
			return nil, err
		}
	}

	session.mu.Lock()
	defer session.mu.Unlock()

	// Process incoming message
	payload, err := session.handshakeState.ReadMessage(nil, message)
	if err != nil {
		return nil, fmt.Errorf("failed to read handshake message: %w", err)
	}

	// Check if we need to send a response
	if !session.isComplete {
		// Generate response message
		response, err := session.handshakeState.WriteMessage(nil, payload)
		if err != nil {
			return nil, fmt.Errorf("failed to write handshake message: %w", err)
		}

		// Check if handshake is complete
		if session.sendCipher, session.recvCipher, err = session.handshakeState.CipherStates(); err == nil {
			session.isComplete = true
			// Get remote static key
			session.remoteStatic = session.handshakeState.PeerStatic()
		}

		return response, nil
	}

	return nil, nil
}

// Encrypt encrypts a message using the established session
func (n *NoiseIKProtocol) Encrypt(sessionID string, plaintext []byte) ([]byte, error) {
	n.mu.RLock()
	session, exists := n.sessions[sessionID]
	n.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("session not found")
	}

	session.mu.Lock()
	defer session.mu.Unlock()

	if !session.isComplete {
		return nil, fmt.Errorf("handshake not complete")
	}

	// Encrypt using send cipher
	ciphertext, err := session.sendCipher.Encrypt(nil, nil, plaintext)
	if err != nil {
		return nil, fmt.Errorf("encryption failed: %w", err)
	}

	return ciphertext, nil
}

// Decrypt decrypts a message using the established session
func (n *NoiseIKProtocol) Decrypt(sessionID string, ciphertext []byte) ([]byte, error) {
	n.mu.RLock()
	session, exists := n.sessions[sessionID]
	n.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("session not found")
	}

	session.mu.Lock()
	defer session.mu.Unlock()

	if !session.isComplete {
		return nil, fmt.Errorf("handshake not complete")
	}

	// Decrypt using receive cipher
	plaintext, err := session.recvCipher.Decrypt(nil, nil, ciphertext)
	if err != nil {
		return nil, fmt.Errorf("decryption failed: %w", err)
	}

	return plaintext, nil
}

// CloseSession closes and removes a session
func (n *NoiseIKProtocol) CloseSession(sessionID string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	delete(n.sessions, sessionID)
}

// GetSessionInfo returns information about a session
func (n *NoiseIKProtocol) GetSessionInfo(sessionID string) (map[string]interface{}, error) {
	n.mu.RLock()
	session, exists := n.sessions[sessionID]
	n.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("session not found")
	}

	session.mu.Lock()
	defer session.mu.Unlock()

	info := map[string]interface{}{
		"is_complete": session.isComplete,
	}

	if session.isComplete && session.remoteStatic != nil {
		info["remote_public_key"] = base64.StdEncoding.EncodeToString(session.remoteStatic)
	}

	return info, nil
}

// Custom implementations for crypto primitives to avoid external dependencies

type curve25519DH struct{}

func (c curve25519DH) GenerateKeypair(random []byte) (noise.DHKey, error) {
	if len(random) < 32 {
		return noise.DHKey{}, fmt.Errorf("not enough random data")
	}
	private := make([]byte, 32)
	copy(private, random[:32])
	public, err := curve25519.X25519(private, curve25519.Basepoint)
	if err != nil {
		return noise.DHKey{}, err
	}
	return noise.DHKey{Private: private, Public: public}, nil
}

func (c curve25519DH) DH(privkey, pubkey []byte) ([]byte, error) {
	return curve25519.X25519(privkey, pubkey)
}

func (c curve25519DH) DHLen() int { return 32 }
func (c curve25519DH) DHName() string { return "25519" }

type chachaPolyCipher struct{}

func (c chachaPolyCipher) Encrypt(dst, ad, plaintext []byte, nonce uint64) ([]byte, error) {
	cipher, err := chacha20poly1305.New(make([]byte, 32)) // Simplified - use proper key
	if err != nil {
		return nil, err
	}
	nonceBytes := make([]byte, 12)
	// Convert nonce to bytes
	for i := 0; i < 8; i++ {
		nonceBytes[i] = byte(nonce >> (i * 8))
	}
	return cipher.Seal(dst, nonceBytes, plaintext, ad), nil
}

func (c chachaPolyCipher) Decrypt(dst, ad, ciphertext []byte, nonce uint64) ([]byte, error) {
	cipher, err := chacha20poly1305.New(make([]byte, 32)) // Simplified - use proper key
	if err != nil {
		return nil, err
	}
	nonceBytes := make([]byte, 12)
	// Convert nonce to bytes
	for i := 0; i < 8; i++ {
		nonceBytes[i] = byte(nonce >> (i * 8))
	}
	return cipher.Open(dst[:0], nonceBytes, ciphertext, ad)
}

func (c chachaPolyCipher) CipherName() string { return "ChaChaPoly" }

type blake2bHash struct{}

func (b blake2bHash) Hash(data []byte) []byte {
	h := blake2b.Sum512(data)
	return h[:]
}

func (b blake2bHash) HashName() string { return "BLAKE2b" }
func (b blake2bHash) HashLen() int     { return 64 }