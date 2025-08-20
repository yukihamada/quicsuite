package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"bufio"

	"github.com/montanaflynn/stats"
	"github.com/pion/webrtc/v3"
)

type Offer struct{ SDP string `json:"sdp"` }
type Answer struct{ SDP string `json:"sdp"` }

type ClientMsg struct {
	Op     string `json:"op"`
	Model  string `json:"model,omitempty"`
	Prompt string `json:"prompt,omitempty"`
	Stream bool   `json:"stream,omitempty"`
	// Noise handshake messages
	NoiseInit     []byte `json:"noise_init,omitempty"`
	NoiseResponse []byte `json:"noise_response,omitempty"`
}

type ServerMsg struct {
	Op      string `json:"op"`
	Content string `json:"content,omitempty"`
	Error   string `json:"error,omitempty"`
	// Noise handshake messages
	NoiseInit     []byte `json:"noise_init,omitempty"`
	NoiseResponse []byte `json:"noise_response,omitempty"`
	// E2E status
	E2EEstablished bool   `json:"e2e_established,omitempty"`
	PublicKey      string `json:"public_key,omitempty"`
}

// TTFTMetrics tracks Time To First Token measurements
type TTFTMetrics struct {
	mu          sync.Mutex
	measurements []float64
}

func (m *TTFTMetrics) Record(ttft time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.measurements = append(m.measurements, float64(ttft.Milliseconds()))
}

func (m *TTFTMetrics) GetStats() (p50, p90 float64, count int) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.measurements) == 0 {
		return 0, 0, 0
	}
	data := stats.LoadRawData(m.measurements)
	p50, _ = stats.Percentile(data, 50)
	p90, _ = stats.Percentile(data, 90)
	return p50, p90, len(m.measurements)
}

var (
	ttftMetrics      = &TTFTMetrics{}
	noiseManager     *NoiseManager
	noiseProtocol    *NoiseIKProtocol // Full Noise IK implementation
	strictLocal      *StrictLocalMode
	fastStartManager *FastStartManager
	autoOptimizer    *AutoOptimizer
	quiverIntegration *QUIVerIntegration
	conversationHistory *ConversationHistory
	globalOllamaManager *OllamaManager
	modelsConfig     *ModelsConfig
)

func main() {
	// Initialize Ollama manager for model optimization
	initOllamaManager()
	initFastOllama()
	
	// Initialize Noise manager (simple for backward compatibility)
	var err error
	devMode := os.Getenv("DEV_MODE") == "1"
	noiseManager, err = NewNoiseManager(devMode)
	if err != nil {
		log.Fatalf("Failed to initialize Noise: %v", err)
	}
	
	// Initialize full Noise IK protocol if not in dev mode
	if !devMode {
		noiseProtocol, err = NewNoiseIKProtocol()
		if err != nil {
			log.Fatalf("Failed to initialize Noise IK protocol: %v", err)
		}
		log.Printf("Noise IK protocol initialized. Public key: %s", noiseProtocol.GetPublicKey())
	} else {
		log.Printf("Noise public key (dev mode): %s", noiseManager.GetPublicKey())
	}
	
	// Initialize Pro features
	ollamaURL := env("OLLAMA_URL", "http://127.0.0.1:11434")
	fastStartManager = NewFastStartManager(ollamaURL)
	autoOptimizer = NewAutoOptimizer()
	quiverIntegration = NewQUIVerIntegration()
	
	// Initialize QUIVer if configured
	if quiverGateway := os.Getenv("QUIVER_GATEWAY"); quiverGateway != "" {
		quiverToken := os.Getenv("QUIVER_API_TOKEN")
		if err := quiverIntegration.Enable(quiverGateway, quiverToken); err != nil {
			log.Printf("Failed to enable QUIVer: %v", err)
		}
	}
	
	// Initialize conversation history
	historyDir := env("HISTORY_DIR", "./conversations")
	conversationHistory, err = NewConversationHistory(historyDir)
	if err != nil {
		log.Printf("Failed to initialize conversation history: %v", err)
	}
	
	// Initialize models config
	modelsConfig, err = NewModelsConfig()
	if err != nil {
		log.Printf("Failed to initialize models config: %v", err)
		modelsConfig = &ModelsConfig{CustomModels: []CustomModel{}}
	}
	
	// Start Fast Start background tasks
	ctx := context.Background()
	fastStartManager.StartBackgroundTasks(ctx)

	// Initialize Strict Local Mode
	strictLocalEnabled := os.Getenv("DISABLE_STRICT_LOCAL") != "1"
	strictLocal = NewStrictLocalMode(strictLocalEnabled)
	if strictLocalEnabled {
		log.Println("Strict Local Mode is ENABLED (default)")
	} else {
		log.Println("WARNING: Strict Local Mode is DISABLED")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) { 
		fmt.Fprintln(w, "ok") 
	})
	mux.HandleFunc("/signaling/offer", handleOffer)
	mux.HandleFunc("/metrics/ttft", handleTTFTMetrics)
	mux.HandleFunc("/noise/pubkey", handleNoisePubKey)
	mux.HandleFunc("/noise/handshake", handleNoiseHandshake)
	mux.HandleFunc("/pairing/info", handlePairingInfo)
	mux.HandleFunc("/api/chat", handleChatProxy)
	mux.HandleFunc("/api/models", handleModelsAPI)
	mux.HandleFunc("/api/models/pull", handleModelPull)
	mux.HandleFunc("/api/pro/fast-start", handleFastStart)
	mux.HandleFunc("/api/pro/optimizer", handleOptimizer)
	mux.HandleFunc("/api/quiver/scope", handleQUIVerScope)
	mux.HandleFunc("/api/quiver/status", handleQUIVerStatus)
	mux.HandleFunc("/api/conversations", handleConversations)
	mux.HandleFunc("/api/conversations/sync", handleConversationSync)
	mux.HandleFunc("/api/models/custom", handleCustomModels)
	mux.HandleFunc("/api/models/custom/add", handleAddCustomModel)
	mux.HandleFunc("/api/models/custom/remove", handleRemoveCustomModel)
	mux.HandleFunc("/signaling/offer/v2", handleOfferWithICERestart)
	mux.HandleFunc("/signaling/ice-restart/answer", handleICERestartAnswer)
	
	addr := ":8443"
	log.Printf("listening on %s", addr)
	
	// Create HTTP server with strict local middleware
	handler := cors(strictLocal.Middleware(mux))
	server := &http.Server{
		Addr:    addr,
		Handler: handler,
	}
	
	log.Fatal(server.ListenAndServe())
}

// strictLocalListener wraps a listener to only accept local connections
type strictLocalListener struct {
	net.Listener
}

func (s *strictLocalListener) Accept() (net.Conn, error) {
	for {
		conn, err := s.Listener.Accept()
		if err != nil {
			return nil, err
		}
		
		// Check if connection is from local network
		if isLocalConnection(conn) {
			return conn, nil
		}
		
		// Reject non-local connections
		conn.Close()
		log.Printf("Rejected non-local connection from %s", conn.RemoteAddr())
	}
}

func isLocalConnection(conn net.Conn) bool {
	addr := conn.RemoteAddr().String()
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return false
	}
	
	ip := net.ParseIP(host)
	if ip == nil {
		return false
	}
	
	// Allow loopback
	if ip.IsLoopback() {
		return true
	}
	
	// Allow private networks (RFC1918)
	if ip.IsPrivate() {
		return true
	}
	
	// Allow link-local
	if ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() {
		return true
	}
	
	// Check for Tailscale CGNAT range (100.64.0.0/10)
	if ip.To4() != nil {
		if ip[0] == 100 && ip[1] >= 64 && ip[1] <= 127 {
			return true
		}
	}
	
	return false
}

func cors(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// In strict local mode, only allow CORS from local origins
		origin := r.Header.Get("Origin")
		if strictLocalMode && origin != "" {
			// Parse origin URL properly
			if strings.HasPrefix(origin, "file://") {
				// Allow file:// origins for local HTML files
			} else if strings.HasPrefix(origin, "http://localhost") || 
					  strings.HasPrefix(origin, "http://127.0.0.1") ||
					  strings.HasPrefix(origin, "http://[::1]") {
				// Allow localhost origins
			} else {
				// Check if it's a local IP
				if u, err := url.Parse(origin); err == nil {
					if host, _, err := net.SplitHostPort(u.Host); err == nil {
						if ip := net.ParseIP(host); ip != nil && !isLocalIP(ip) {
							http.Error(w, "Forbidden: non-local origin", 403)
							return
						}
					} else {
						// No port in URL
						if ip := net.ParseIP(u.Host); ip != nil && !isLocalIP(ip) {
							http.Error(w, "Forbidden: non-local origin", 403)
							return
						}
					}
				}
			}
		}
		
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Headers", "content-type")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		if r.Method == http.MethodOptions {
			w.WriteHeader(204)
			return
		}
		h.ServeHTTP(w, r)
	})
}

func localOnly(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strictLocalMode {
			// Check if request is from local network
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err != nil {
				http.Error(w, "Invalid remote address", 400)
				return
			}
			
			ip := net.ParseIP(host)
			if !isLocalIP(ip) {
				http.Error(w, "Forbidden: non-local access", 403)
				return
			}
		}
		h.ServeHTTP(w, r)
	})
}

func isLocalIP(ip net.IP) bool {
	if ip == nil {
		return false
	}
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || 
		(ip.To4() != nil && ip[0] == 100 && ip[1] >= 64 && ip[1] <= 127) // Tailscale CGNAT
}

func handleNoisePubKey(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	pubKey := ""
	if noiseProtocol != nil {
		pubKey = noiseProtocol.GetPublicKey()
	} else if noiseManager != nil {
		pubKey = noiseManager.GetPublicKey()
	}
	json.NewEncoder(w).Encode(map[string]string{
		"public_key": pubKey,
	})
}

func handleNoiseHandshake(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	if noiseProtocol == nil {
		http.Error(w, "Noise IK not available in dev mode", http.StatusBadRequest)
		return
	}
	
	var req struct {
		SessionID string `json:"session_id"`
		Message   []byte `json:"message"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	
	// Process handshake message
	response, err := noiseProtocol.ProcessHandshakeMessage(req.SessionID, req.Message)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	
	// Get session info
	info, _ := noiseProtocol.GetSessionInfo(req.SessionID)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"response": response,
		"complete": info["is_complete"],
	})
}

func handleTTFTMetrics(w http.ResponseWriter, r *http.Request) {
	p50, p90, count := ttftMetrics.GetStats()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"p50_ms": p50,
		"p90_ms": p90,
		"count":  count,
	})
}

func handleOffer(w http.ResponseWriter, r *http.Request) {
	var off Offer
	if err := json.NewDecoder(r.Body).Decode(&off); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}

	api := webrtc.NewAPI()
	
	// Configure ICE servers including public TURN for NAT traversal
	iceServers := []webrtc.ICEServer{
		{URLs: []string{"stun:stun.l.google.com:19302", "stun:stun1.l.google.com:19302"}},
	}
	
	// Add configured TURN servers or use public ones for testing
	if turnURLs := envURLs("TURN_URLS"); len(turnURLs) > 0 {
		iceServers = append(iceServers, webrtc.ICEServer{
			URLs:       turnURLs,
			Username:   os.Getenv("TURN_USER"),
			Credential: os.Getenv("TURN_PASS"),
		})
	} else {
		// Default to public TURN servers for testing
		iceServers = append(iceServers, 
			webrtc.ICEServer{
				URLs:       []string{"turn:openrelay.metered.ca:80"},
				Username:   "openrelayproject",
				Credential: "openrelayproject",
			},
			webrtc.ICEServer{
				URLs:       []string{"turn:openrelay.metered.ca:443"},
				Username:   "openrelayproject",
				Credential: "openrelayproject",
			},
		)
	}
	
	pc, err := api.NewPeerConnection(webrtc.Configuration{
		ICEServers: iceServers,
	})
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	defer pc.Close()

	// Generate peer ID for this connection
	peerID := fmt.Sprintf("peer-%d", time.Now().UnixNano())
	var e2eEstablished bool
	var sessionMux sync.RWMutex

	dc, err := pc.CreateDataChannel("llm", nil)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	
	dc.OnOpen(func() {
		// Send server public key when channel opens
		_ = dc.SendText(mustJSON(ServerMsg{
			Op:        "noise_pubkey",
			PublicKey: noiseManager.GetPublicKey(),
		}))
	})
	
	dc.OnClose(func() {
		// Clean up Noise session
		noiseManager.CloseSession(peerID)
		log.Printf("DataChannel closed, removed session for %s", peerID)
	})
	
	dc.OnMessage(func(msg webrtc.DataChannelMessage) {
		// Try to decrypt if E2E is established
		sessionMux.RLock()
		isE2E := e2eEstablished
		sessionMux.RUnlock()

		var msgData []byte
		if isE2E {
			// Try to decrypt
			var decrypted []byte
			var err error
			
			// Use full Noise IK if available
			if noiseProtocol != nil {
				decrypted, err = noiseProtocol.Decrypt(peerID, msg.Data)
			} else {
				decrypted, err = noiseManager.Decrypt(peerID, msg.Data)
			}
			
			if err != nil {
				log.Printf("Failed to decrypt message: %v", err)
				_ = dc.SendText(mustJSON(ServerMsg{Op: "error", Error: "decryption failed"}))
				return
			}
			msgData = decrypted
		} else {
			msgData = msg.Data
		}

		var cm ClientMsg
		if err := json.Unmarshal(msgData, &cm); err != nil {
			_ = dc.SendText(mustJSON(ServerMsg{Op: "error", Error: "bad json"}))
			return
		}

		switch cm.Op {
		case "noise_init":
			// Handle Noise handshake initiation
			var response []byte
			var err error
			
			// Use full Noise IK if available, otherwise fall back to simple
			if noiseProtocol != nil {
				response, err = noiseProtocol.ProcessHandshakeMessage(peerID, cm.NoiseInit)
			} else {
				response, err = noiseManager.HandleHandshake(peerID, cm.NoiseInit)
			}
			
			if err != nil {
				_ = dc.SendText(mustJSON(ServerMsg{Op: "error", Error: fmt.Sprintf("handshake failed: %v", err)}))
				return
			}
			_ = dc.SendText(mustJSON(ServerMsg{Op: "noise_response", NoiseResponse: response}))
			
			sessionMux.Lock()
			e2eEstablished = true
			sessionMux.Unlock()
			
			_ = dc.SendText(mustJSON(ServerMsg{Op: "e2e_established", E2EEstablished: true}))
			log.Printf("E2E established with %s (IK: %v)", peerID, noiseProtocol != nil)

		case "ping":
			response := mustJSON(ServerMsg{Op: "pong"})
			if isE2E {
				encrypted, _ := noiseManager.Encrypt(peerID, []byte(response))
				_ = dc.Send(encrypted)
			} else {
				_ = dc.SendText(response)
			}

		case "chat":
			model := cm.Model
			if model == "" || model == "auto" {
				// Use Auto Optimizer to select best model
				model = autoOptimizer.SelectOptimalModel(cm.Prompt, peerID)
			}
			// Check if model is preloaded by Fast Start
			if fastStartManager.IsModelPreloaded(model) {
				log.Printf("🚀 Using preloaded model: %s", model)
				fastStartManager.UpdateLastUsed(model)
			} else {
				// Ensure model is warmed up
				if globalOllamaManager != nil {
					globalOllamaManager.WarmupModel(model)
					globalOllamaManager.UpdateLastUsed(model)
				}
			}
			go proxyOllamaStream(dc, peerID, model, cm.Prompt, true, isE2E)

		default:
			_ = dc.SendText(mustJSON(ServerMsg{Op: "error", Error: "unknown op"}))
		}
	})

	offer := webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: off.SDP}
	if err := pc.SetRemoteDescription(offer); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	
	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	
	done := webrtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(answer); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	<-done
	
	_ = json.NewEncoder(w).Encode(Answer{SDP: pc.LocalDescription().SDP})
}

func proxyOllamaStream(dc *webrtc.DataChannel, peerID, model, prompt string, stream bool, isE2E bool) {
	// Record start time for TTFT
	startTime := time.Now()
	firstTokenSent := false
	
	// Use fast client if available
	if globalFastClient != nil {
		// Optimize prompt
		prompt = OptimizePrompt(prompt)
		
		// Select best model if not specified
		if model == "" || model == "qwen3:4b" {
			model = GetFastestModel(len(prompt))
		}
		
		globalFastClient.StreamChat(model, prompt, func(content string, err error) {
			if err != nil {
				sendMessage(dc, peerID, ServerMsg{Op: "error", Error: err.Error()}, isE2E)
				return
			}
			
			if content != "" {
				// Record TTFT on first token
				if !firstTokenSent {
					ttft := time.Since(startTime)
					ttftMetrics.Record(ttft)
					log.Printf("TTFT: %dms (model: %s)", ttft.Milliseconds(), model)
					firstTokenSent = true
				}
				
				sendMessage(dc, peerID, ServerMsg{Op: "delta", Content: content}, isE2E)
			}
		})
		
		sendMessage(dc, peerID, ServerMsg{Op: "done"}, isE2E)
		return
	}
	
	// Get optimized settings
	options := map[string]interface{}{
		"num_predict": 512,
	}
	if globalOllamaManager != nil {
		optSettings := globalOllamaManager.GetOptimizedSettings(model)
		for k, v := range optSettings {
			options[k] = v
		}
	}
	
	payload := map[string]any{
		"model":       model,
		"stream":      true,
		"messages":    []map[string]string{{"role": "user", "content": prompt}},
		"options":     options,
	}
	
	b, _ := json.Marshal(payload)
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	
	// Check if Ollama URL would violate strict local mode
	ollamaURL := env("OLLAMA_URL", "http://127.0.0.1:11434")
	if strictLocalMode && !isLocalURL(ollamaURL) {
		sendMessage(dc, peerID, ServerMsg{Op: "error", Error: "Ollama URL violates strict local mode"}, isE2E)
		return
	}
	
	req, _ := http.NewRequestWithContext(ctx, "POST", ollamaURL+"/api/chat", bytes.NewReader(b))
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		sendMessage(dc, peerID, ServerMsg{Op: "error", Error: "ollama connect failed"}, isE2E)
		return
	}
	defer resp.Body.Close()
	
	dec := json.NewDecoder(resp.Body)
	var ln struct {
		Model   string `json:"model"`
		Message struct{ Role, Content string } `json:"message"`
		Done    bool `json:"done"`
	}
	
	for {
		if err := dec.Decode(&ln); err != nil {
			if err == io.EOF {
				break
			}
			sendMessage(dc, peerID, ServerMsg{Op: "error", Error: "decode error"}, isE2E)
			return
		}
		
		if ln.Message.Content != "" {
			// Record TTFT on first token
			if !firstTokenSent {
				ttft := time.Since(startTime)
				ttftMetrics.Record(ttft)
				log.Printf("TTFT: %dms", ttft.Milliseconds())
				firstTokenSent = true
			}
			
			sendMessage(dc, peerID, ServerMsg{Op: "delta", Content: ln.Message.Content}, isE2E)
		}
		
		if ln.Done {
			break
		}
	}
	
	sendMessage(dc, peerID, ServerMsg{Op: "done"}, isE2E)
}

func sendMessage(dc *webrtc.DataChannel, peerID string, msg ServerMsg, isE2E bool) error {
	data := mustJSON(msg)
	if isE2E {
		var encrypted []byte
		var err error
		
		// Use full Noise IK if available
		if noiseProtocol != nil {
			encrypted, err = noiseProtocol.Encrypt(peerID, []byte(data))
		} else {
			encrypted, err = noiseManager.Encrypt(peerID, []byte(data))
		}
		
		if err != nil {
			return err
		}
		return dc.Send(encrypted)
	}
	return dc.SendText(data)
}

func isLocalURL(urlStr string) bool {
	if strings.HasPrefix(urlStr, "http://127.0.0.1") || 
	   strings.HasPrefix(urlStr, "http://localhost") ||
	   strings.HasPrefix(urlStr, "http://[::1]") {
		return true
	}
	
	// Parse URL and check if host is local
	if strings.Contains(urlStr, "://") {
		parts := strings.Split(urlStr, "://")
		if len(parts) > 1 {
			hostPort := strings.Split(parts[1], "/")[0]
			host := strings.Split(hostPort, ":")[0]
			ip := net.ParseIP(host)
			if ip != nil {
				return isLocalIP(ip)
			}
		}
	}
	
	return false
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func envURLs(k string) []string {
	if v := os.Getenv(k); v != "" {
		return []string{v}
	}
	return nil
}

func mustJSON(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}

// handleChatProxy proxies chat requests to Ollama with TTFT tracking
func handleChatProxy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Read request body
	var requestBody map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Get model or use optimized default
	model, _ := requestBody["model"].(string)
	if model == "" {
		// Auto-select based on prompt length
		if messages, ok := requestBody["messages"].([]interface{}); ok && len(messages) > 0 {
			if msg, ok := messages[0].(map[string]interface{}); ok {
				if content, ok := msg["content"].(string); ok {
					model = GetFastestModel(len(content))
				}
			}
		}
		if model == "" {
			model = "qwen3:4b"
		}
		requestBody["model"] = model
	}

	// Add optimized settings
	if _, hasOptions := requestBody["options"]; !hasOptions && globalOllamaManager != nil {
		requestBody["options"] = globalOllamaManager.GetOptimizedSettings(model)
	}

	// Forward to Ollama
	ollamaURL := env("OLLAMA_URL", "http://127.0.0.1:11434")
	
	body, _ := json.Marshal(requestBody)
	proxyReq, err := http.NewRequest("POST", ollamaURL+"/api/chat", bytes.NewReader(body))
	if err != nil {
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}

	proxyReq.Header.Set("Content-Type", "application/json")

	// Track TTFT
	startTime := time.Now()
	firstTokenSent := false

	client := &http.Client{Timeout: 2 * time.Minute}
	resp, err := client.Do(proxyReq)
	if err != nil {
		http.Error(w, "Failed to connect to Ollama", http.StatusServiceUnavailable)
		return
	}
	defer resp.Body.Close()

	// Set headers for streaming
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")

	// Stream response
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "Streaming not supported", http.StatusInternalServerError)
		return
	}

	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Bytes()
		
		// Track TTFT on first content
		if !firstTokenSent && bytes.Contains(line, []byte(`"content"`)) {
			ttft := time.Since(startTime)
			ttftMetrics.Record(ttft)
			log.Printf("Proxy TTFT: %dms (model: %s)", ttft.Milliseconds(), model)
			firstTokenSent = true
		}

		// Write to response
		w.Write(line)
		w.Write([]byte("\n"))
		flusher.Flush()
	}
}

// handleModelsAPI returns available models from Ollama
func handleModelsAPI(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	ollamaURL := env("OLLAMA_URL", "http://127.0.0.1:11434")
	
	// Check strict local mode
	if strictLocalMode && !isLocalURL(ollamaURL) {
		http.Error(w, "Ollama URL violates strict local mode", http.StatusForbidden)
		return
	}
	
	req, err := http.NewRequest("GET", ollamaURL+"/api/tags", nil)
	if err != nil {
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "Failed to connect to Ollama", http.StatusServiceUnavailable)
		return
	}
	defer resp.Body.Close()

	var ollamaResp struct {
		Models []struct {
			Name       string    `json:"name"`
			Size       int64     `json:"size"`
			ModifiedAt time.Time `json:"modified_at"`
		} `json:"models"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&ollamaResp); err != nil {
		http.Error(w, "Failed to decode Ollama response", http.StatusInternalServerError)
		return
	}

	// Transform to our format
	models := make([]map[string]interface{}, len(ollamaResp.Models))
	for i, model := range ollamaResp.Models {
		models[i] = map[string]interface{}{
			"name":        model.Name,
			"displayName": getDisplayName(model.Name),
			"size":        model.Size,
			"description": getModelDescription(model.Name),
			"modified_at": model.ModifiedAt,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"models": models,
	})
}

// handleModelPull downloads a model via Ollama
func handleModelPull(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var request struct {
		Name string `json:"name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if request.Name == "" {
		http.Error(w, "Model name is required", http.StatusBadRequest)
		return
	}

	ollamaURL := env("OLLAMA_URL", "http://127.0.0.1:11434")
	
	// Check strict local mode
	if strictLocalMode && !isLocalURL(ollamaURL) {
		http.Error(w, "Ollama URL violates strict local mode", http.StatusForbidden)
		return
	}

	// Forward to Ollama
	body, _ := json.Marshal(map[string]string{"name": request.Name})
	req, err := http.NewRequest("POST", ollamaURL+"/api/pull", bytes.NewReader(body))
	if err != nil {
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{Timeout: 5 * time.Minute} // Longer timeout for downloads
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "Failed to connect to Ollama", http.StatusServiceUnavailable)
		return
	}
	defer resp.Body.Close()

	// Stream the response back to client
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(resp.StatusCode)
	
	io.Copy(w, resp.Body)
	
	log.Printf("Model pull initiated: %s", request.Name)
}

// getDisplayName returns a user-friendly name for a model
func getDisplayName(name string) string {
	displayNames := map[string]string{
		// Qwen3 Series (2025 Latest)
		"qwen3:0.6b":            "Qwen3 0.6B",
		"qwen3:1.7b":            "Qwen3 1.7B", 
		"qwen3:4b":              "Qwen3 4B",
		"qwen3:8b":              "Qwen3 8B",
		"qwen3:14b":             "Qwen3 14B",
		"qwen3:32b":             "Qwen3 32B",
		"qwen3-coder:30b":       "Qwen3 Coder 30B",
		
		// OpenAI GPT-OSS (2025)
		"gpt-oss:20b":           "GPT-OSS 20B",
		"gpt-oss:120b":          "GPT-OSS 120B",
		
		// Jan-Nano Series (Extended Context)
		"mannix/jan-nano":       "Jan Nano 32K",
		"yasserrmd/jan-nano-4b": "Jan Nano 128K",
		
		// Previous Generation Models
		"qwen2.5:3b":          "Qwen2.5 3B",
		"qwen2.5:7b":          "Qwen2.5 7B",
		"qwen2.5:14b":         "Qwen2.5 14B",
		"qwen2.5-coder:7b":    "Qwen2.5 Coder 7B",
		"phi3:mini":           "Phi3 Mini",
		"phi3:medium":         "Phi3 Medium",
		"smollm2:135m":        "SmolLM2 135M",
		"smollm2:360m":        "SmolLM2 360M",
		"smollm2:1.7b":        "SmolLM2 1.7B",
		"llama3.2:1b":         "Llama 3.2 1B",
		"llama3.2:3b":         "Llama 3.2 3B",
		"llama3.3:70b":        "Llama 3.3 70B",
		"gemma2:2b":           "Gemma2 2B",
		"gemma2:9b":           "Gemma2 9B",
		"gemma2:27b":          "Gemma2 27B",
		"mistral:7b":          "Mistral 7B",
		"mistral-nemo:12b":    "Mistral Nemo 12B",
		"codellama:7b":        "Code Llama 7B",
		"codellama:13b":       "Code Llama 13B",
		"deepseek-coder:6.7b": "DeepSeek Coder 6.7B",
		"solar:10.7b":         "Solar 10.7B",
		"nous-hermes2:10.7b":  "Nous Hermes2 10.7B",
	}
	
	if display, exists := displayNames[name]; exists {
		return display
	}
	return name
}

// getModelDescription returns a description for a model
func getModelDescription(name string) string {
	descriptions := map[string]string{
		// Qwen3 Series (2025 Latest)
		"qwen3:0.6b":            "Ultra-compact Qwen3 model",
		"qwen3:1.7b":            "Small Qwen3 model",
		"qwen3:4b":              "Efficient Qwen3 model",
		"qwen3:8b":              "Balanced Qwen3 model",
		"qwen3:14b":             "Powerful Qwen3 model", 
		"qwen3:32b":             "Large Qwen3 model",
		"qwen3-coder:30b":       "Most agentic code model in Qwen series",
		
		// OpenAI GPT-OSS (2025)
		"gpt-oss:20b":           "OpenAI's open-weight model for local use",
		"gpt-oss:120b":          "OpenAI's flagship open-weight model",
		
		// Jan-Nano Series (Extended Context)
		"mannix/jan-nano":       "4B model optimized for deep research (32K context)",
		"yasserrmd/jan-nano-4b": "4B model with native 128K context window",
		
		// Previous Generation Models
		"qwen2.5:3b":          "Fast and efficient for most tasks",
		"qwen2.5:7b":          "High-quality Qwen model",
		"qwen2.5:14b":         "Powerful Qwen model",
		"qwen2.5-coder:7b":    "Specialized for coding",
		"phi3:mini":           "Microsoft's compact model",
		"phi3:medium":         "Microsoft's balanced model",
		"smollm2:135m":        "Ultra-lightweight model",
		"smollm2:360m":        "Lightweight model",
		"smollm2:1.7b":        "Small but capable model",
		"llama3.2:1b":         "Meta's compact model",
		"llama3.2:3b":         "Meta's balanced model",
		"llama3.3:70b":        "Meta's latest flagship model",
		"gemma2:2b":           "Google's efficient model",
		"gemma2:9b":           "Google's powerful model",
		"gemma2:27b":          "Google's large model",
		"mistral:7b":          "High-quality general purpose",
		"mistral-nemo:12b":    "Mistral's latest model",
		"codellama:7b":        "Specialized for coding tasks",
		"codellama:13b":       "Large coding model",
		"deepseek-coder:6.7b": "Advanced coding model",
		"solar:10.7b":         "High-performance model",
		"nous-hermes2:10.7b":  "Fine-tuned assistant model",
	}
	
	if description, exists := descriptions[name]; exists {
		return description
	}
	return "AI language model"
}

// handleFastStart handles Pro Fast Start API
func handleFastStart(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Get Fast Start status
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(fastStartManager.GetStatus())
		
	case http.MethodPost:
		// Preload a model
		var request struct {
			Model string `json:"model"`
		}
		
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		
		if request.Model == "" {
			http.Error(w, "Model name is required", http.StatusBadRequest)
			return
		}
		
		if err := fastStartManager.PreloadModel(request.Model); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "preloading",
			"model":  request.Model,
		})
		
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleOptimizer handles Pro Auto Optimizer API
func handleOptimizer(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Get optimizer stats
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(autoOptimizer.GetOptimizationStats())
		
	case http.MethodPost:
		// Set user preference or get optimal model
		var request struct {
			Action      string  `json:"action"`
			UserID      string  `json:"user_id"`
			Prompt      string  `json:"prompt"`
			QualityBias float64 `json:"quality_bias"`
		}
		
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		
		switch request.Action {
		case "select_model":
			if request.Prompt == "" {
				http.Error(w, "Prompt is required", http.StatusBadRequest)
				return
			}
			
			optimalModel := autoOptimizer.SelectOptimalModel(request.Prompt, request.UserID)
			
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"model":         optimalModel,
				"is_preloaded":  fastStartManager.IsModelPreloaded(optimalModel),
				"optimized_for": "auto",
			})
			
		case "set_preference":
			if request.UserID == "" {
				http.Error(w, "User ID is required", http.StatusBadRequest)
				return
			}
			
			autoOptimizer.SetUserPreference(request.UserID, request.QualityBias)
			
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{
				"status": "preference_updated",
			})
			
		case "get_recommendations":
			if request.UserID == "" {
				http.Error(w, "User ID is required", http.StatusBadRequest)
				return
			}
			
			recommendations := autoOptimizer.GetRecommendedModelsForUser(request.UserID)
			
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]interface{}{
				"recommendations": recommendations,
			})
			
		default:
			http.Error(w, "Invalid action", http.StatusBadRequest)
		}
		
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleQUIVerScope handles QUIVer scope management
func handleQUIVerScope(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"scope": quiverIntegration.GetScope(),
		})
		
	case http.MethodPost:
		var request struct {
			Scope string `json:"scope"`
		}
		
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		
		if err := quiverIntegration.SetScope(request.Scope); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "scope_updated",
			"scope":  request.Scope,
		})
		
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleQUIVerStatus handles QUIVer status endpoint
func handleQUIVerStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(quiverIntegration.GetProviderStats())
}

// handleConversations handles conversation history API
func handleConversations(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// List conversations
		userID := r.URL.Query().Get("user_id")
		if userID == "" {
			http.Error(w, "user_id is required", http.StatusBadRequest)
			return
		}
		
		limit := 20
		if l := r.URL.Query().Get("limit"); l != "" {
			if parsed, err := strconv.Atoi(l); err == nil {
				limit = parsed
			}
		}
		
		conversations := conversationHistory.ListConversations(userID, limit)
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"conversations": conversations,
			"count":         len(conversations),
		})
		
	case http.MethodPost:
		// Add message to conversation
		var request struct {
			ConversationID string  `json:"conversation_id"`
			UserID         string  `json:"user_id"`
			DeviceID       string  `json:"device_id"`
			Message        Message `json:"message"`
		}
		
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		
		if request.ConversationID == "" {
			request.ConversationID = fmt.Sprintf("conv-%d", time.Now().UnixNano())
		}
		
		err := conversationHistory.AddMessage(
			request.ConversationID,
			request.UserID,
			request.DeviceID,
			request.Message,
		)
		
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":          "message_added",
			"conversation_id": request.ConversationID,
		})
		
	case http.MethodDelete:
		// Delete conversation
		conversationID := r.URL.Query().Get("conversation_id")
		userID := r.URL.Query().Get("user_id")
		
		if conversationID == "" || userID == "" {
			http.Error(w, "conversation_id and user_id are required", http.StatusBadRequest)
			return
		}
		
		err := conversationHistory.DeleteConversation(conversationID, userID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status": "conversation_deleted",
		})
		
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleConversationSync handles device sync
func handleConversationSync(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		var request struct {
			DeviceID   string    `json:"device_id"`
			DeviceName string    `json:"device_name"`
			Platform   string    `json:"platform"`
			LastSync   time.Time `json:"last_sync"`
		}
		
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			http.Error(w, "Invalid request body", http.StatusBadRequest)
			return
		}
		
		// Register device if needed
		if request.DeviceName != "" {
			device := DeviceInfo{
				DeviceID:    request.DeviceID,
				DeviceName:  request.DeviceName,
				Platform:    request.Platform,
				SyncEnabled: true,
			}
			conversationHistory.RegisterDevice(device)
		}
		
		// Get updated conversations
		updated, err := conversationHistory.SyncConversations(request.DeviceID, request.LastSync)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"updated_conversations": updated,
			"count":                 len(updated),
			"sync_time":             time.Now(),
		})
		
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}