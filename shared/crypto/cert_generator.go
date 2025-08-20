package crypto

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"fmt"
	"math/big"
	"net"
	"os"
	"path/filepath"
	"time"
)

// CertificateGenerator generates mTLS certificates for QuicSuite components
type CertificateGenerator struct {
	certDir string
}

// NewCertificateGenerator creates a new certificate generator
func NewCertificateGenerator(certDir string) *CertificateGenerator {
	return &CertificateGenerator{
		certDir: certDir,
	}
}

// GenerateCACertificate generates a CA certificate
func (cg *CertificateGenerator) GenerateCACertificate() error {
	// Generate CA key
	caPub, caPriv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("failed to generate CA key: %w", err)
	}

	// Create CA certificate template
	caTemplate := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization:  []string{"QuicSuite"},
			Country:       []string{"US"},
			Province:      []string{""},
			Locality:      []string{""},
			StreetAddress: []string{""},
			PostalCode:    []string{""},
			CommonName:    "QuicSuite Root CA",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(365 * 24 * 10 * time.Hour), // 10 years
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign | x509.KeyUsageDigitalSignature,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            2,
	}

	// Create CA certificate
	caCertDER, err := x509.CreateCertificate(rand.Reader, caTemplate, caTemplate, caPub, caPriv)
	if err != nil {
		return fmt.Errorf("failed to create CA certificate: %w", err)
	}

	// Save CA certificate
	if err := cg.saveCertificate("ca", caCertDER, caPriv); err != nil {
		return fmt.Errorf("failed to save CA certificate: %w", err)
	}

	return nil
}

// GenerateComponentCertificate generates a certificate for a component
func (cg *CertificateGenerator) GenerateComponentCertificate(component string, caCert *x509.Certificate, caPriv ed25519.PrivateKey) error {
	// Generate component key
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return fmt.Errorf("failed to generate component key: %w", err)
	}

	// Create certificate template
	template := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().Unix()),
		Subject: pkix.Name{
			Organization: []string{"QuicSuite"},
			CommonName:   fmt.Sprintf("QuicSuite %s", component),
		},
		NotBefore:    time.Now(),
		NotAfter:     time.Now().Add(365 * 24 * time.Hour), // 1 year
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		IPAddresses:  []net.IP{net.IPv4(127, 0, 0, 1), net.IPv6loopback},
		DNSNames:     []string{"localhost", component + ".quicsuite.local"},
	}

	// Add SAN for Unix Domain Socket
	template.URIs = []*net.IPNet{
		{IP: net.IPv4(0, 0, 0, 0), Mask: net.IPv4Mask(0, 0, 0, 0)},
	}

	// Create certificate
	certDER, err := x509.CreateCertificate(rand.Reader, template, caCert, pub, caPriv)
	if err != nil {
		return fmt.Errorf("failed to create component certificate: %w", err)
	}

	// Save component certificate
	if err := cg.saveCertificate(component, certDER, priv); err != nil {
		return fmt.Errorf("failed to save component certificate: %w", err)
	}

	return nil
}

// GenerateAllCertificates generates all required certificates
func (cg *CertificateGenerator) GenerateAllCertificates() error {
	// Ensure certificate directory exists
	if err := os.MkdirAll(cg.certDir, 0700); err != nil {
		return fmt.Errorf("failed to create certificate directory: %w", err)
	}

	// Generate CA certificate
	if err := cg.GenerateCACertificate(); err != nil {
		return err
	}

	// Load CA certificate
	caCert, caPriv, err := cg.loadCACertificate()
	if err != nil {
		return fmt.Errorf("failed to load CA certificate: %w", err)
	}

	// Generate component certificates
	components := []string{"quicpair", "quiver-provider", "admin"}
	for _, component := range components {
		if err := cg.GenerateComponentCertificate(component, caCert, caPriv); err != nil {
			return fmt.Errorf("failed to generate %s certificate: %w", component, err)
		}
	}

	return nil
}

// saveCertificate saves a certificate and key to disk
func (cg *CertificateGenerator) saveCertificate(name string, certDER []byte, priv ed25519.PrivateKey) error {
	// Save certificate
	certPath := filepath.Join(cg.certDir, name+".crt")
	certFile, err := os.OpenFile(certPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("failed to create certificate file: %w", err)
	}
	defer certFile.Close()

	if err := pem.Encode(certFile, &pem.Block{
		Type:  "CERTIFICATE",
		Bytes: certDER,
	}); err != nil {
		return fmt.Errorf("failed to encode certificate: %w", err)
	}

	// Save private key
	keyPath := filepath.Join(cg.certDir, name+".key")
	keyFile, err := os.OpenFile(keyPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0600)
	if err != nil {
		return fmt.Errorf("failed to create key file: %w", err)
	}
	defer keyFile.Close()

	privBytes, err := x509.MarshalPKCS8PrivateKey(priv)
	if err != nil {
		return fmt.Errorf("failed to marshal private key: %w", err)
	}

	if err := pem.Encode(keyFile, &pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: privBytes,
	}); err != nil {
		return fmt.Errorf("failed to encode private key: %w", err)
	}

	return nil
}

// loadCACertificate loads the CA certificate and key
func (cg *CertificateGenerator) loadCACertificate() (*x509.Certificate, ed25519.PrivateKey, error) {
	// Load CA certificate
	certPEM, err := os.ReadFile(filepath.Join(cg.certDir, "ca.crt"))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read CA certificate: %w", err)
	}

	certBlock, _ := pem.Decode(certPEM)
	if certBlock == nil {
		return nil, nil, fmt.Errorf("failed to decode CA certificate")
	}

	caCert, err := x509.ParseCertificate(certBlock.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse CA certificate: %w", err)
	}

	// Load CA private key
	keyPEM, err := os.ReadFile(filepath.Join(cg.certDir, "ca.key"))
	if err != nil {
		return nil, nil, fmt.Errorf("failed to read CA private key: %w", err)
	}

	keyBlock, _ := pem.Decode(keyPEM)
	if keyBlock == nil {
		return nil, nil, fmt.Errorf("failed to decode CA private key")
	}

	privKey, err := x509.ParsePKCS8PrivateKey(keyBlock.Bytes)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to parse CA private key: %w", err)
	}

	caPriv, ok := privKey.(ed25519.PrivateKey)
	if !ok {
		return nil, nil, fmt.Errorf("CA private key is not Ed25519")
	}

	return caCert, caPriv, nil
}