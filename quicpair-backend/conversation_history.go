package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ConversationHistory manages conversation history across devices
type ConversationHistory struct {
	mu              sync.RWMutex
	conversations   map[string]*Conversation
	storageDir      string
	maxHistory      int
	syncEnabled     bool
	deviceRegistry  map[string]*DeviceInfo
}

// Conversation represents a single conversation
type Conversation struct {
	ID        string     `json:"id"`
	UserID    string     `json:"user_id"`
	Messages  []Message  `json:"messages"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	Devices   []string   `json:"devices"`
	Title     string     `json:"title"`
	Model     string     `json:"model"`
	Tags      []string   `json:"tags"`
}

// Message represents a single message in a conversation
type Message struct {
	ID        string    `json:"id"`
	Role      string    `json:"role"` // "user" or "assistant"
	Content   string    `json:"content"`
	Model     string    `json:"model,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	DeviceID  string    `json:"device_id"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// DeviceInfo represents information about a connected device
type DeviceInfo struct {
	DeviceID     string    `json:"device_id"`
	DeviceName   string    `json:"device_name"`
	LastSeen     time.Time `json:"last_seen"`
	Platform     string    `json:"platform"`
	AppVersion   string    `json:"app_version"`
	SyncEnabled  bool      `json:"sync_enabled"`
}

// NewConversationHistory creates a new conversation history manager
func NewConversationHistory(storageDir string) (*ConversationHistory, error) {
	// Create storage directory if it doesn't exist
	if err := os.MkdirAll(storageDir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create storage directory: %w", err)
	}

	ch := &ConversationHistory{
		conversations:  make(map[string]*Conversation),
		storageDir:     storageDir,
		maxHistory:     100, // Keep last 100 conversations
		syncEnabled:    true,
		deviceRegistry: make(map[string]*DeviceInfo),
	}

	// Load existing conversations
	ch.loadConversations()

	return ch, nil
}

// AddMessage adds a message to a conversation
func (ch *ConversationHistory) AddMessage(conversationID, userID, deviceID string, msg Message) error {
	ch.mu.Lock()
	defer ch.mu.Unlock()

	// Create conversation if it doesn't exist
	conv, exists := ch.conversations[conversationID]
	if !exists {
		conv = &Conversation{
			ID:        conversationID,
			UserID:    userID,
			Messages:  []Message{},
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
			Devices:   []string{deviceID},
		}
		ch.conversations[conversationID] = conv
	}

	// Add message
	msg.ID = fmt.Sprintf("%s-%d", conversationID, len(conv.Messages))
	msg.Timestamp = time.Now()
	msg.DeviceID = deviceID
	conv.Messages = append(conv.Messages, msg)
	conv.UpdatedAt = time.Now()

	// Update device list
	deviceFound := false
	for _, d := range conv.Devices {
		if d == deviceID {
			deviceFound = true
			break
		}
	}
	if !deviceFound {
		conv.Devices = append(conv.Devices, deviceID)
	}

	// Auto-generate title from first user message if not set
	if conv.Title == "" && msg.Role == "user" && len(conv.Messages) == 1 {
		conv.Title = ch.generateTitle(msg.Content)
	}

	// Save to disk
	return ch.saveConversation(conv)
}

// GetConversation retrieves a conversation
func (ch *ConversationHistory) GetConversation(conversationID string) (*Conversation, error) {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	conv, exists := ch.conversations[conversationID]
	if !exists {
		return nil, fmt.Errorf("conversation not found")
	}

	return conv, nil
}

// ListConversations lists conversations for a user
func (ch *ConversationHistory) ListConversations(userID string, limit int) []Conversation {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	conversations := []Conversation{}
	for _, conv := range ch.conversations {
		if conv.UserID == userID {
			conversations = append(conversations, *conv)
		}
	}

	// Sort by updated time (newest first)
	for i := 0; i < len(conversations); i++ {
		for j := i + 1; j < len(conversations); j++ {
			if conversations[j].UpdatedAt.After(conversations[i].UpdatedAt) {
				conversations[i], conversations[j] = conversations[j], conversations[i]
			}
		}
	}

	// Apply limit
	if limit > 0 && len(conversations) > limit {
		conversations = conversations[:limit]
	}

	return conversations
}

// SyncConversations syncs conversations between devices
func (ch *ConversationHistory) SyncConversations(deviceID string, lastSync time.Time) ([]Conversation, error) {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	if !ch.syncEnabled {
		return nil, fmt.Errorf("sync is disabled")
	}

	// Get device info
	device, exists := ch.deviceRegistry[deviceID]
	if !exists || !device.SyncEnabled {
		return nil, fmt.Errorf("device not registered or sync disabled")
	}

	// Find conversations updated after last sync
	updated := []Conversation{}
	for _, conv := range ch.conversations {
		// Check if device has access to this conversation
		hasAccess := false
		for _, d := range conv.Devices {
			if d == deviceID {
				hasAccess = true
				break
			}
		}

		if hasAccess && conv.UpdatedAt.After(lastSync) {
			updated = append(updated, *conv)
		}
	}

	// Update device last seen
	device.LastSeen = time.Now()

	return updated, nil
}

// RegisterDevice registers a device for sync
func (ch *ConversationHistory) RegisterDevice(device DeviceInfo) error {
	ch.mu.Lock()
	defer ch.mu.Unlock()

	device.LastSeen = time.Now()
	ch.deviceRegistry[device.DeviceID] = &device

	log.Printf("📱 Registered device: %s (%s)", device.DeviceName, device.Platform)
	return nil
}

// DeleteConversation deletes a conversation
func (ch *ConversationHistory) DeleteConversation(conversationID, userID string) error {
	ch.mu.Lock()
	defer ch.mu.Unlock()

	conv, exists := ch.conversations[conversationID]
	if !exists {
		return fmt.Errorf("conversation not found")
	}

	if conv.UserID != userID {
		return fmt.Errorf("unauthorized")
	}

	// Delete from memory
	delete(ch.conversations, conversationID)

	// Delete from disk
	filename := filepath.Join(ch.storageDir, conversationID+".json")
	return os.Remove(filename)
}

// SearchConversations searches conversations by content
func (ch *ConversationHistory) SearchConversations(userID, query string) []Conversation {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	results := []Conversation{}
	queryLower := strings.ToLower(query)

	for _, conv := range ch.conversations {
		if conv.UserID != userID {
			continue
		}

		// Search in title
		if strings.Contains(strings.ToLower(conv.Title), queryLower) {
			results = append(results, *conv)
			continue
		}

		// Search in messages
		for _, msg := range conv.Messages {
			if strings.Contains(strings.ToLower(msg.Content), queryLower) {
				results = append(results, *conv)
				break
			}
		}
	}

	return results
}

// generateTitle generates a title from the first message
func (ch *ConversationHistory) generateTitle(content string) string {
	// Simple title generation - take first 50 chars
	title := content
	if len(title) > 50 {
		title = title[:47] + "..."
	}
	return title
}

// saveConversation saves a conversation to disk
func (ch *ConversationHistory) saveConversation(conv *Conversation) error {
	filename := filepath.Join(ch.storageDir, conv.ID+".json")
	
	data, err := json.MarshalIndent(conv, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal conversation: %w", err)
	}

	return os.WriteFile(filename, data, 0644)
}

// loadConversations loads conversations from disk
func (ch *ConversationHistory) loadConversations() {
	files, err := os.ReadDir(ch.storageDir)
	if err != nil {
		log.Printf("Failed to read conversations directory: %v", err)
		return
	}

	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".json") {
			continue
		}

		filename := filepath.Join(ch.storageDir, file.Name())
		data, err := os.ReadFile(filename)
		if err != nil {
			log.Printf("Failed to read conversation file %s: %v", file.Name(), err)
			continue
		}

		var conv Conversation
		if err := json.Unmarshal(data, &conv); err != nil {
			log.Printf("Failed to unmarshal conversation %s: %v", file.Name(), err)
			continue
		}

		ch.conversations[conv.ID] = &conv
	}

	log.Printf("📚 Loaded %d conversations from disk", len(ch.conversations))
}

// CleanupOldConversations removes old conversations beyond the limit
func (ch *ConversationHistory) CleanupOldConversations() {
	ch.mu.Lock()
	defer ch.mu.Unlock()

	if len(ch.conversations) <= ch.maxHistory {
		return
	}

	// Get all conversations sorted by update time
	type convInfo struct {
		id        string
		updatedAt time.Time
	}

	convList := []convInfo{}
	for id, conv := range ch.conversations {
		convList = append(convList, convInfo{id: id, updatedAt: conv.UpdatedAt})
	}

	// Sort by updated time (oldest first)
	for i := 0; i < len(convList); i++ {
		for j := i + 1; j < len(convList); j++ {
			if convList[j].updatedAt.Before(convList[i].updatedAt) {
				convList[i], convList[j] = convList[j], convList[i]
			}
		}
	}

	// Remove oldest conversations
	toRemove := len(convList) - ch.maxHistory
	for i := 0; i < toRemove; i++ {
		delete(ch.conversations, convList[i].id)
		
		// Delete from disk
		filename := filepath.Join(ch.storageDir, convList[i].id+".json")
		os.Remove(filename)
	}

	log.Printf("🧹 Cleaned up %d old conversations", toRemove)
}

// GetStats returns statistics about conversation history
func (ch *ConversationHistory) GetStats() map[string]interface{} {
	ch.mu.RLock()
	defer ch.mu.RUnlock()

	totalMessages := 0
	userCount := make(map[string]bool)
	deviceCount := make(map[string]bool)

	for _, conv := range ch.conversations {
		totalMessages += len(conv.Messages)
		userCount[conv.UserID] = true
		for _, device := range conv.Devices {
			deviceCount[device] = true
		}
	}

	return map[string]interface{}{
		"total_conversations": len(ch.conversations),
		"total_messages":      totalMessages,
		"unique_users":        len(userCount),
		"unique_devices":      len(deviceCount),
		"registered_devices":  len(ch.deviceRegistry),
		"sync_enabled":        ch.syncEnabled,
		"max_history":         ch.maxHistory,
	}
}