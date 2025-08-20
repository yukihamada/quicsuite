package crypto

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"net"
	"os"
	"path/filepath"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials"
)

const (
	// UDS socket path
	DefaultSocketPath = "/var/run/qv.sock"
	
	// Certificate paths
	CertDir = "/usr/local/etc/quicsuite/certs"
)

// UDSDialer implements a Unix Domain Socket dialer with mTLS
type UDSDialer struct {
	socketPath string
	tlsConfig  *tls.Config
}

// NewUDSDialer creates a new UDS dialer with mTLS
func NewUDSDialer(socketPath string, clientCert, clientKey, caCert []byte) (*UDSDialer, error) {
	// Load client certificate
	cert, err := tls.X509KeyPair(clientCert, clientKey)
	if err != nil {
		return nil, fmt.Errorf("failed to load client certificate: %w", err)
	}

	// Create certificate pool for CA
	caCertPool := x509.NewCertPool()
	if ok := caCertPool.AppendCertsFromPEM(caCert); !ok {
		return nil, fmt.Errorf("failed to parse CA certificate")
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		RootCAs:      caCertPool,
		MinVersion:   tls.VersionTLS13,
		CipherSuites: []uint16{
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_CHACHA20_POLY1305_SHA256,
		},
	}

	return &UDSDialer{
		socketPath: socketPath,
		tlsConfig:  tlsConfig,
	}, nil
}

// DialGRPC creates a gRPC connection over UDS with mTLS
func (d *UDSDialer) DialGRPC(ctx context.Context) (*grpc.ClientConn, error) {
	// Custom dialer for UDS
	dialer := func(ctx context.Context, addr string) (net.Conn, error) {
		return net.Dial("unix", d.socketPath)
	}

	// Create transport credentials
	creds := credentials.NewTLS(d.tlsConfig)

	// Dial with custom dialer and TLS
	conn, err := grpc.DialContext(ctx,
		"unix:"+d.socketPath,
		grpc.WithTransportCredentials(creds),
		grpc.WithContextDialer(dialer),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to dial gRPC: %w", err)
	}

	return conn, nil
}

// UDSListener implements a Unix Domain Socket listener with mTLS
type UDSListener struct {
	socketPath string
	tlsConfig  *tls.Config
}

// NewUDSListener creates a new UDS listener with mTLS
func NewUDSListener(socketPath string, serverCert, serverKey, caCert []byte) (*UDSListener, error) {
	// Load server certificate
	cert, err := tls.X509KeyPair(serverCert, serverKey)
	if err != nil {
		return nil, fmt.Errorf("failed to load server certificate: %w", err)
	}

	// Create certificate pool for client CA
	clientCACertPool := x509.NewCertPool()
	if ok := clientCACertPool.AppendCertsFromPEM(caCert); !ok {
		return nil, fmt.Errorf("failed to parse client CA certificate")
	}

	tlsConfig := &tls.Config{
		Certificates: []tls.Certificate{cert},
		ClientAuth:   tls.RequireAndVerifyClientCert,
		ClientCAs:    clientCACertPool,
		MinVersion:   tls.VersionTLS13,
		CipherSuites: []uint16{
			tls.TLS_AES_256_GCM_SHA384,
			tls.TLS_CHACHA20_POLY1305_SHA256,
		},
	}

	return &UDSListener{
		socketPath: socketPath,
		tlsConfig:  tlsConfig,
	}, nil
}

// Serve starts the gRPC server on UDS with mTLS
func (l *UDSListener) Serve(server *grpc.Server) error {
	// Ensure socket directory exists
	socketDir := filepath.Dir(l.socketPath)
	if err := os.MkdirAll(socketDir, 0755); err != nil {
		return fmt.Errorf("failed to create socket directory: %w", err)
	}

	// Remove existing socket file
	os.Remove(l.socketPath)

	// Create Unix listener
	listener, err := net.Listen("unix", l.socketPath)
	if err != nil {
		return fmt.Errorf("failed to listen on UDS: %w", err)
	}

	// Set socket permissions
	if err := os.Chmod(l.socketPath, 0600); err != nil {
		listener.Close()
		return fmt.Errorf("failed to set socket permissions: %w", err)
	}

	// Create TLS listener
	tlsListener := tls.NewListener(listener, l.tlsConfig)

	// Serve gRPC
	return server.Serve(tlsListener)
}

// LoadCertificates loads certificates from the filesystem
func LoadCertificates(role string) (cert, key, ca []byte, err error) {
	certPath := filepath.Join(CertDir, role+".crt")
	keyPath := filepath.Join(CertDir, role+".key")
	caPath := filepath.Join(CertDir, "ca.crt")

	cert, err = os.ReadFile(certPath)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to read certificate: %w", err)
	}

	key, err = os.ReadFile(keyPath)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to read key: %w", err)
	}

	ca, err = os.ReadFile(caPath)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("failed to read CA certificate: %w", err)
	}

	return cert, key, ca, nil
}