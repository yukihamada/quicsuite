package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// QUIVerIntegration handles integration with QUIVer network
type QUIVerIntegration struct {
	mu              sync.RWMutex
	enabled         bool
	gatewayURL      string
	apiToken        string
	scope           string // "local", "quiver", "hybrid"
	providerStats   map[string]*ProviderInfo
	httpClient      *http.Client
	lastHealthCheck time.Time
	isHealthy       bool
}

// ProviderInfo represents information about a QUIVer provider
type ProviderInfo struct {
	ID         string
	Models     []string
	Location   string
	Latency    time.Duration
	Reputation float64
	LastSeen   time.Time
}

// QUIVerRequest represents a request to QUIVer network
type QUIVerRequest struct {
	Model   string `json:"model"`
	Prompt  string `json:"prompt"`
	Token   string `json:"token"`
	Stream  bool   `json:"stream"`
	Options map[string]interface{} `json:"options,omitempty"`
}

// NewQUIVerIntegration creates a new QUIVer integration
func NewQUIVerIntegration() *QUIVerIntegration {
	return &QUIVerIntegration{
		enabled:       false,
		scope:         "local", // Default to local only
		providerStats: make(map[string]*ProviderInfo),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// SetScope sets the compute scope
func (q *QUIVerIntegration) SetScope(scope string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	switch scope {
	case "local", "quiver", "hybrid":
		q.scope = scope
		log.Printf("🌐 QUIVer: Scope set to %s", scope)
		return nil
	default:
		return fmt.Errorf("invalid scope: %s", scope)
	}
}

// GetScope returns the current scope
func (q *QUIVerIntegration) GetScope() string {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.scope
}

// Enable enables QUIVer integration
func (q *QUIVerIntegration) Enable(gatewayURL, apiToken string) error {
	q.mu.Lock()
	defer q.mu.Unlock()

	if gatewayURL == "" {
		return fmt.Errorf("gateway URL is required")
	}

	q.gatewayURL = strings.TrimSuffix(gatewayURL, "/")
	q.apiToken = apiToken
	q.enabled = true

	// Start health check
	go q.startHealthCheck()

	log.Printf("✅ QUIVer integration enabled with gateway: %s", q.gatewayURL)
	return nil
}

// Disable disables QUIVer integration
func (q *QUIVerIntegration) Disable() {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.enabled = false
	q.scope = "local"
	log.Printf("❌ QUIVer integration disabled")
}

// IsEnabled returns whether QUIVer integration is enabled
func (q *QUIVerIntegration) IsEnabled() bool {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.enabled
}

// ShouldUseQUIVer determines if a request should be routed to QUIVer
func (q *QUIVerIntegration) ShouldUseQUIVer(model string, promptLength int) bool {
	q.mu.RLock()
	defer q.mu.RUnlock()

	if !q.enabled || !q.isHealthy {
		return false
	}

	switch q.scope {
	case "local":
		return false
	case "quiver":
		return true
	case "hybrid":
		// Use QUIVer for large models or long prompts
		isLargeModel := strings.Contains(model, "70b") || strings.Contains(model, "120b") || 
		                strings.Contains(model, "30b") || strings.Contains(model, "32b")
		isLongPrompt := promptLength > 4000
		return isLargeModel || isLongPrompt
	default:
		return false
	}
}

// ProxyToQUIVer proxies a request to QUIVer network
func (q *QUIVerIntegration) ProxyToQUIVer(ctx context.Context, model, prompt string, stream bool) (*http.Response, error) {
	q.mu.RLock()
	gatewayURL := q.gatewayURL
	apiToken := q.apiToken
	q.mu.RUnlock()

	if gatewayURL == "" {
		return nil, fmt.Errorf("QUIVer gateway not configured")
	}

	// Create QUIVer request
	quiverReq := QUIVerRequest{
		Model:  model,
		Prompt: prompt,
		Token:  apiToken,
		Stream: stream,
		Options: map[string]interface{}{
			"temperature": 0.7,
			"max_tokens":  2048,
		},
	}

	jsonData, err := json.Marshal(quiverReq)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	// Create HTTP request
	req, err := http.NewRequestWithContext(ctx, "POST", gatewayURL+"/api/v1/generate", bytes.NewReader(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	if apiToken != "" {
		req.Header.Set("Authorization", "Bearer "+apiToken)
	}

	// Send request
	resp, err := q.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("QUIVer request failed: %w", err)
	}

	return resp, nil
}

// StreamFromQUIVer streams a response from QUIVer
func (q *QUIVerIntegration) StreamFromQUIVer(ctx context.Context, model, prompt string, callback func(string, error)) error {
	resp, err := q.ProxyToQUIVer(ctx, model, prompt, true)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("QUIVer returned status %d: %s", resp.StatusCode, string(body))
	}

	// Stream response
	decoder := json.NewDecoder(resp.Body)
	for {
		var chunk map[string]interface{}
		if err := decoder.Decode(&chunk); err != nil {
			if err == io.EOF {
				break
			}
			callback("", err)
			return err
		}

		if content, ok := chunk["content"].(string); ok {
			callback(content, nil)
		}

		if done, ok := chunk["done"].(bool); ok && done {
			break
		}
	}

	return nil
}

// GetProviderStats returns statistics about QUIVer providers
func (q *QUIVerIntegration) GetProviderStats() map[string]interface{} {
	q.mu.RLock()
	defer q.mu.RUnlock()

	stats := map[string]interface{}{
		"enabled":         q.enabled,
		"scope":           q.scope,
		"is_healthy":      q.isHealthy,
		"last_health":     q.lastHealthCheck,
		"provider_count":  len(q.providerStats),
		"gateway_url":     q.gatewayURL,
	}

	providers := []map[string]interface{}{}
	for id, info := range q.providerStats {
		providers = append(providers, map[string]interface{}{
			"id":         id,
			"models":     info.Models,
			"location":   info.Location,
			"latency_ms": info.Latency.Milliseconds(),
			"reputation": info.Reputation,
			"last_seen":  info.LastSeen,
		})
	}
	stats["providers"] = providers

	return stats
}

// startHealthCheck periodically checks QUIVer gateway health
func (q *QUIVerIntegration) startHealthCheck() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		q.checkHealth()
		
		// Stop if disabled
		q.mu.RLock()
		enabled := q.enabled
		q.mu.RUnlock()
		
		if !enabled {
			return
		}
	}
}

// checkHealth checks the health of QUIVer gateway
func (q *QUIVerIntegration) checkHealth() {
	q.mu.RLock()
	gatewayURL := q.gatewayURL
	q.mu.RUnlock()

	if gatewayURL == "" {
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", gatewayURL+"/health", nil)
	if err != nil {
		q.setHealthy(false)
		return
	}

	resp, err := q.httpClient.Do(req)
	if err != nil {
		q.setHealthy(false)
		return
	}
	defer resp.Body.Close()

	q.setHealthy(resp.StatusCode == http.StatusOK)

	// Try to get provider stats
	if resp.StatusCode == http.StatusOK {
		q.fetchProviderStats()
	}
}

// setHealthy updates the health status
func (q *QUIVerIntegration) setHealthy(healthy bool) {
	q.mu.Lock()
	defer q.mu.Unlock()

	q.isHealthy = healthy
	q.lastHealthCheck = time.Now()
	
	if !healthy {
		log.Printf("⚠️  QUIVer gateway unhealthy")
	}
}

// fetchProviderStats fetches provider statistics from QUIVer
func (q *QUIVerIntegration) fetchProviderStats() {
	q.mu.RLock()
	gatewayURL := q.gatewayURL
	q.mu.RUnlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, "GET", gatewayURL+"/api/v1/providers", nil)
	if err != nil {
		return
	}

	resp, err := q.httpClient.Do(req)
	if err != nil {
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return
	}

	var providers []struct {
		ID         string   `json:"id"`
		Models     []string `json:"models"`
		Location   string   `json:"location"`
		Reputation float64  `json:"reputation"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&providers); err != nil {
		return
	}

	q.mu.Lock()
	defer q.mu.Unlock()

	// Update provider stats
	for _, p := range providers {
		q.providerStats[p.ID] = &ProviderInfo{
			ID:         p.ID,
			Models:     p.Models,
			Location:   p.Location,
			Reputation: p.Reputation,
			LastSeen:   time.Now(),
		}
	}
}

// MigrateToQUIVer migrates a model request to QUIVer network
func (q *QUIVerIntegration) MigrateToQUIVer(userID string, reason string) {
	log.Printf("🔄 Migrating user %s to QUIVer network (reason: %s)", userID, reason)
	// In a real implementation, this would handle session migration
}