package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/pion/webrtc/v3"
)

// ICERestartManager manages WebRTC peer connections with ICE restart capability
type ICERestartManager struct {
	mu          sync.RWMutex
	connections map[string]*RestartableConnection
}

// RestartableConnection represents a WebRTC connection that supports ICE restart
type RestartableConnection struct {
	pc              *webrtc.PeerConnection
	dc              *webrtc.DataChannel
	lastActivity    time.Time
	restartCount    int
	peerID          string
	onMessageHandler func(webrtc.DataChannelMessage)
	mu              sync.Mutex
}

// NewICERestartManager creates a new ICE restart manager
func NewICERestartManager() *ICERestartManager {
	manager := &ICERestartManager{
		connections: make(map[string]*RestartableConnection),
	}
	
	// Start monitoring goroutine
	go manager.monitorConnections()
	
	return manager
}

// CreateConnection creates a new WebRTC connection with ICE restart support
func (m *ICERestartManager) CreateConnection(offer webrtc.SessionDescription, peerID string) (*webrtc.SessionDescription, error) {
	api := webrtc.NewAPI()
	
	// Configure ICE servers
	iceServers := []webrtc.ICEServer{
		{URLs: []string{"stun:stun.l.google.com:19302", "stun:stun1.l.google.com:19302"}},
	}
	
	// Add TURN servers
	if turnURLs := envURLs("TURN_URLS"); len(turnURLs) > 0 {
		iceServers = append(iceServers, webrtc.ICEServer{
			URLs:       turnURLs,
			Username:   env("TURN_USER", ""),
			Credential: env("TURN_PASS", ""),
		})
	}
	
	// Create peer connection with restart-friendly config
	pc, err := api.NewPeerConnection(webrtc.Configuration{
		ICEServers:           iceServers,
		ICETransportPolicy:   webrtc.ICETransportPolicyAll,
		BundlePolicy:         webrtc.BundlePolicyMaxBundle,
		RTCPMuxPolicy:        webrtc.RTCPMuxPolicyRequire,
		ICECandidatePoolSize: 10, // Pre-gather candidates for faster reconnection
	})
	if err != nil {
		return nil, err
	}
	
	// Create data channel
	dc, err := pc.CreateDataChannel("llm", &webrtc.DataChannelInit{
		Ordered:        webrtc.Bool(true),
		MaxRetransmits: webrtc.Uint16(3), // Limit retransmits for lower latency
	})
	if err != nil {
		pc.Close()
		return nil, err
	}
	
	// Create restartable connection
	conn := &RestartableConnection{
		pc:           pc,
		dc:           dc,
		lastActivity: time.Now(),
		peerID:       peerID,
	}
	
	// Set up ICE connection state monitoring
	pc.OnICEConnectionStateChange(func(state webrtc.ICEConnectionState) {
		log.Printf("ICE Connection State for %s: %s", peerID, state.String())
		
		switch state {
		case webrtc.ICEConnectionStateDisconnected:
			// Start ICE restart timer
			go m.scheduleICERestart(peerID, 100*time.Millisecond)
			
		case webrtc.ICEConnectionStateFailed:
			// Immediate ICE restart
			go m.performICERestart(peerID)
			
		case webrtc.ICEConnectionStateConnected:
			// Reset restart count on successful connection
			conn.mu.Lock()
			conn.restartCount = 0
			conn.lastActivity = time.Now()
			conn.mu.Unlock()
		}
	})
	
	// Set up data channel handlers
	dc.OnOpen(func() {
		log.Printf("DataChannel opened for %s", peerID)
		conn.lastActivity = time.Now()
	})
	
	dc.OnMessage(func(msg webrtc.DataChannelMessage) {
		conn.lastActivity = time.Now()
		if conn.onMessageHandler != nil {
			conn.onMessageHandler(msg)
		}
	})
	
	// Store connection
	m.mu.Lock()
	m.connections[peerID] = conn
	m.mu.Unlock()
	
	// Set remote description
	if err := pc.SetRemoteDescription(offer); err != nil {
		m.RemoveConnection(peerID)
		return nil, err
	}
	
	// Create answer
	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		m.RemoveConnection(peerID)
		return nil, err
	}
	
	// Set local description
	if err := pc.SetLocalDescription(answer); err != nil {
		m.RemoveConnection(peerID)
		return nil, err
	}
	
	return &answer, nil
}

// scheduleICERestart schedules an ICE restart after a delay
func (m *ICERestartManager) scheduleICERestart(peerID string, delay time.Duration) {
	time.Sleep(delay)
	
	m.mu.RLock()
	conn, exists := m.connections[peerID]
	m.mu.RUnlock()
	
	if !exists {
		return
	}
	
	// Check if still disconnected
	if conn.pc.ICEConnectionState() == webrtc.ICEConnectionStateDisconnected {
		m.performICERestart(peerID)
	}
}

// performICERestart performs an ICE restart for a connection
func (m *ICERestartManager) performICERestart(peerID string) {
	m.mu.RLock()
	conn, exists := m.connections[peerID]
	m.mu.RUnlock()
	
	if !exists {
		return
	}
	
	conn.mu.Lock()
	defer conn.mu.Unlock()
	
	// Limit restart attempts
	if conn.restartCount >= 5 {
		log.Printf("Max ICE restart attempts reached for %s", peerID)
		m.RemoveConnection(peerID)
		return
	}
	
	conn.restartCount++
	startTime := time.Now()
	
	log.Printf("Performing ICE restart #%d for %s", conn.restartCount, peerID)
	
	// Create offer with ICE restart
	offer, err := conn.pc.CreateOffer(&webrtc.OfferOptions{
		ICERestart: true,
	})
	if err != nil {
		log.Printf("Failed to create ICE restart offer: %v", err)
		return
	}
	
	// Set local description
	if err := conn.pc.SetLocalDescription(offer); err != nil {
		log.Printf("Failed to set local description for ICE restart: %v", err)
		return
	}
	
	// Notify client about ICE restart
	if conn.dc.ReadyState() == webrtc.DataChannelStateOpen {
		restartMsg := ServerMsg{
			Op: "ice_restart",
			Content: mustJSON(map[string]interface{}{
				"offer": offer,
				"restart_count": conn.restartCount,
			}),
		}
		conn.dc.SendText(mustJSON(restartMsg))
	}
	
	log.Printf("ICE restart initiated in %v", time.Since(startTime))
}

// SetMessageHandler sets the message handler for a connection
func (m *ICERestartManager) SetMessageHandler(peerID string, handler func(webrtc.DataChannelMessage)) {
	m.mu.RLock()
	conn, exists := m.connections[peerID]
	m.mu.RUnlock()
	
	if exists {
		conn.onMessageHandler = handler
	}
}

// RemoveConnection removes a connection from the manager
func (m *ICERestartManager) RemoveConnection(peerID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	
	if conn, exists := m.connections[peerID]; exists {
		conn.pc.Close()
		delete(m.connections, peerID)
		log.Printf("Removed connection for %s", peerID)
	}
}

// monitorConnections monitors connections and cleans up stale ones
func (m *ICERestartManager) monitorConnections() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()
	
	for range ticker.C {
		m.mu.RLock()
		peerIDs := make([]string, 0, len(m.connections))
		for peerID := range m.connections {
			peerIDs = append(peerIDs, peerID)
		}
		m.mu.RUnlock()
		
		for _, peerID := range peerIDs {
			m.mu.RLock()
			conn, exists := m.connections[peerID]
			m.mu.RUnlock()
			
			if !exists {
				continue
			}
			
			// Remove connections idle for more than 5 minutes
			if time.Since(conn.lastActivity) > 5*time.Minute {
				log.Printf("Removing idle connection for %s", peerID)
				m.RemoveConnection(peerID)
			}
		}
	}
}

// Global ICE restart manager
var iceRestartManager = NewICERestartManager()

// handleOfferWithICERestart handles WebRTC offers with ICE restart support
func handleOfferWithICERestart(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SDP    string `json:"sdp"`
		PeerID string `json:"peer_id"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	// Generate peer ID if not provided
	if req.PeerID == "" {
		req.PeerID = fmt.Sprintf("peer-%d", time.Now().UnixNano())
	}
	
	offer := webrtc.SessionDescription{
		Type: webrtc.SDPTypeOffer,
		SDP:  req.SDP,
	}
	
	answer, err := iceRestartManager.CreateConnection(offer, req.PeerID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"sdp":     answer.SDP,
		"peer_id": req.PeerID,
	})
}

// handleICERestartAnswer handles ICE restart answers from clients
func handleICERestartAnswer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		SDP    string `json:"sdp"`
		PeerID string `json:"peer_id"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	iceRestartManager.mu.RLock()
	conn, exists := iceRestartManager.connections[req.PeerID]
	iceRestartManager.mu.RUnlock()
	
	if !exists {
		http.Error(w, "Connection not found", http.StatusNotFound)
		return
	}
	
	answer := webrtc.SessionDescription{
		Type: webrtc.SDPTypeAnswer,
		SDP:  req.SDP,
	}
	
	if err := conn.pc.SetRemoteDescription(answer); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]bool{"success": true})
}