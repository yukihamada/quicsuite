package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

// PairingInfo contains all information needed for secure pairing
type PairingInfo struct {
	URL       string `json:"url"`
	PublicKey string `json:"public_key"`
	DeviceID  string `json:"device_id"`
	Timestamp int64  `json:"timestamp"`
	Version   string `json:"version"`
}

// handlePairingInfo returns the complete pairing information for QR code
func handlePairingInfo(w http.ResponseWriter, r *http.Request) {
	// Get server's public key
	pubKey := ""
	if noiseProtocol != nil {
		pubKey = noiseProtocol.GetPublicKey()
	} else if noiseManager != nil {
		pubKey = noiseManager.GetPublicKey()
	}

	// Get the server URL from request
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	host := r.Host
	
	pairingInfo := PairingInfo{
		URL:       fmt.Sprintf("%s://%s/signaling/offer", scheme, host),
		PublicKey: pubKey,
		DeviceID:  "mac-" + generateDeviceID(),
		Timestamp: time.Now().Unix(),
		Version:   "1.0",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(pairingInfo)
}

// generateDeviceID creates a short device identifier
func generateDeviceID() string {
	// In production, this should be persistent
	return fmt.Sprintf("%d", time.Now().Unix()%1000000)
}