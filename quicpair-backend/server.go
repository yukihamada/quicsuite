package main

import (
	"context"
	"crypto/ed25519"
	"fmt"
	"log"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	apiv1 "github.com/quicsuite/quicsuite/api/v1"
	"github.com/quicsuite/quicsuite/shared/crypto"
)

type Server struct {
	apiv1.UnimplementedPairingServiceServer
	apiv1.UnimplementedInferenceServiceServer
	apiv1.UnimplementedAdminServiceServer

	keyStore     *crypto.KeyStore
	noiseManager *crypto.NoiseManager
	config       *Config
}

type Config struct {
	SocketPath string
	CertDir    string
	Mode       string // "private" | "friends" | "public"
}

func NewServer(config *Config) (*Server, error) {
	// Initialize key store
	keyStore := crypto.NewKeyStore()

	// Load or generate root identity
	pub, priv, err := keyStore.LoadRootIdentity()
	if err != nil {
		log.Println("Root identity not found, generating new one...")
		pub, priv, err = keyStore.GenerateRootIdentity()
		if err != nil {
			return nil, fmt.Errorf("failed to generate root identity: %w", err)
		}
		
		// Generate recovery code
		recoveryCode, err := keyStore.GenerateRecoveryCode(priv)
		if err != nil {
			return nil, fmt.Errorf("failed to generate recovery code: %w", err)
		}
		
		log.Printf("IMPORTANT: Save this recovery code: %s\n", recoveryCode)
	}

	// Derive app key for QuicPair
	appPub, appPriv, err := crypto.DeriveAppKey(priv, crypto.QuicPairContext)
	if err != nil {
		return nil, fmt.Errorf("failed to derive app key: %w", err)
	}

	log.Printf("QuicPair public key: %x\n", appPub)

	// Initialize Noise manager
	noiseManager := crypto.NewNoiseManager(appPriv)

	return &Server{
		keyStore:     keyStore,
		noiseManager: noiseManager,
		config:       config,
	}, nil
}

// BeginPairing starts a new pairing session
func (s *Server) BeginPairing(ctx context.Context, req *apiv1.BeginPairingRequest) (*apiv1.BeginPairingResponse, error) {
	// Create pairing session
	pairingInfo, err := s.noiseManager.BeginPairing()
	if err != nil {
		return nil, fmt.Errorf("failed to begin pairing: %w", err)
	}

	// Generate QR code URI
	qrURI, err := s.noiseManager.GenerateQRCode(pairingInfo)
	if err != nil {
		return nil, fmt.Errorf("failed to generate QR code: %w", err)
	}

	return &apiv1.BeginPairingResponse{
		PairingId:         pairingInfo.ID,
		QrCodeUri:         qrURI,
		EphemeralPublicKey: []byte(pairingInfo.EphemeralKey),
		ExpiresAt:         pairingInfo.ExpiresAt,
	}, nil
}

// GetStatus returns the current server status
func (s *Server) GetStatus(ctx context.Context, req *apiv1.GetStatusRequest) (*apiv1.GetStatusResponse, error) {
	return &apiv1.GetStatusResponse{
		Version:         "1.0.0",
		Mode:            s.config.Mode,
		ProviderActive:  true,
		ActiveConnections: 0, // TODO: Implement connection tracking
		UptimeSeconds:   0,   // TODO: Implement uptime tracking
		SystemInfo: map[string]string{
			"os":   "darwin",
			"arch": "arm64",
		},
	}, nil
}

// SetMode changes the operational mode
func (s *Server) SetMode(ctx context.Context, req *apiv1.SetModeRequest) (*apiv1.SetModeResponse, error) {
	previousMode := s.config.Mode
	s.config.Mode = req.Mode

	log.Printf("Mode changed from %s to %s\n", previousMode, req.Mode)

	return &apiv1.SetModeResponse{
		Success:      true,
		PreviousMode: previousMode,
		CurrentMode:  req.Mode,
	}, nil
}

func main() {
	// Default configuration
	config := &Config{
		SocketPath: crypto.DefaultSocketPath,
		CertDir:    crypto.CertDir,
		Mode:       "private",
	}

	// Create server
	server, err := NewServer(config)
	if err != nil {
		log.Fatalf("Failed to create server: %v", err)
	}

	// Generate certificates if needed
	certGen := crypto.NewCertificateGenerator(config.CertDir)
	if _, err := os.Stat(filepath.Join(config.CertDir, "ca.crt")); os.IsNotExist(err) {
		log.Println("Generating mTLS certificates...")
		if err := certGen.GenerateAllCertificates(); err != nil {
			log.Fatalf("Failed to generate certificates: %v", err)
		}
	}

	// Load certificates
	serverCert, serverKey, caCert, err := crypto.LoadCertificates("quicpair")
	if err != nil {
		log.Fatalf("Failed to load certificates: %v", err)
	}

	// Create UDS listener with mTLS
	listener, err := crypto.NewUDSListener(config.SocketPath, serverCert, serverKey, caCert)
	if err != nil {
		log.Fatalf("Failed to create UDS listener: %v", err)
	}

	// Create gRPC server
	grpcServer := grpc.NewServer()
	
	// Register services
	apiv1.RegisterPairingServiceServer(grpcServer, server)
	apiv1.RegisterInferenceServiceServer(grpcServer, server)
	apiv1.RegisterAdminServiceServer(grpcServer, server)

	// Enable reflection
	reflection.Register(grpcServer)

	// Handle shutdown
	shutdown := make(chan os.Signal, 1)
	signal.Notify(shutdown, os.Interrupt, syscall.SIGTERM)

	// Start server in goroutine
	go func() {
		log.Printf("QuicSuite server listening on %s\n", config.SocketPath)
		if err := listener.Serve(grpcServer); err != nil {
			log.Fatalf("Failed to serve: %v", err)
		}
	}()

	// Wait for shutdown
	<-shutdown
	log.Println("Shutting down...")

	grpcServer.GracefulStop()
	os.Remove(config.SocketPath)
}