package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

// FastStartManager handles model preloading for Pro users
type FastStartManager struct {
	mu              sync.RWMutex
	preloadedModels map[string]*PreloadedModel
	modelStatus     map[string]ModelLoadStatus
	httpClient      *http.Client
	ollamaURL       string
}

// PreloadedModel represents a model that's been preloaded in memory
type PreloadedModel struct {
	Name         string
	LoadedAt     time.Time
	LastUsed     time.Time
	MemoryUsage  int64
	WarmupStatus string
}

// ModelLoadStatus represents the loading status of a model
type ModelLoadStatus struct {
	IsLoading   bool
	IsLoaded    bool
	LoadError   error
	LoadStarted time.Time
	LoadTime    time.Duration
}

// NewFastStartManager creates a new fast start manager
func NewFastStartManager(ollamaURL string) *FastStartManager {
	return &FastStartManager{
		preloadedModels: make(map[string]*PreloadedModel),
		modelStatus:     make(map[string]ModelLoadStatus),
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
		ollamaURL: ollamaURL,
	}
}

// PreloadModel loads a model into memory for fast startup
func (fsm *FastStartManager) PreloadModel(modelName string) error {
	fsm.mu.Lock()
	defer fsm.mu.Unlock()

	// Check if already loading or loaded
	if status, exists := fsm.modelStatus[modelName]; exists {
		if status.IsLoading {
			return fmt.Errorf("model %s is already being loaded", modelName)
		}
		if status.IsLoaded {
			return nil // Already loaded
		}
	}

	// Mark as loading
	fsm.modelStatus[modelName] = ModelLoadStatus{
		IsLoading:   true,
		LoadStarted: time.Now(),
	}

	// Start loading in background
	go fsm.loadModelAsync(modelName)

	return nil
}

// loadModelAsync loads a model asynchronously
func (fsm *FastStartManager) loadModelAsync(modelName string) {
	startTime := time.Now()

	// Warmup the model by sending a dummy request
	warmupPayload := map[string]interface{}{
		"model":  modelName,
		"prompt": "Hello",
		"options": map[string]interface{}{
			"num_predict": 1,
			"temperature": 0,
		},
	}

	jsonData, _ := json.Marshal(warmupPayload)
	req, err := http.NewRequest("POST", fsm.ollamaURL+"/api/generate", strings.NewReader(string(jsonData)))
	if err != nil {
		fsm.updateLoadStatus(modelName, false, err, time.Since(startTime))
		return
	}

	req.Header.Set("Content-Type", "application/json")
	resp, err := fsm.httpClient.Do(req)
	if err != nil {
		fsm.updateLoadStatus(modelName, false, err, time.Since(startTime))
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fsm.updateLoadStatus(modelName, false, fmt.Errorf("warmup failed with status %d", resp.StatusCode), time.Since(startTime))
		return
	}

	// Model successfully loaded
	fsm.mu.Lock()
	defer fsm.mu.Unlock()

	fsm.preloadedModels[modelName] = &PreloadedModel{
		Name:         modelName,
		LoadedAt:     time.Now(),
		LastUsed:     time.Now(),
		WarmupStatus: "ready",
	}

	fsm.modelStatus[modelName] = ModelLoadStatus{
		IsLoading: false,
		IsLoaded:  true,
		LoadTime:  time.Since(startTime),
	}

	log.Printf("✅ Fast Start: Model %s preloaded in %v", modelName, time.Since(startTime))
}

// updateLoadStatus updates the loading status of a model
func (fsm *FastStartManager) updateLoadStatus(modelName string, success bool, err error, loadTime time.Duration) {
	fsm.mu.Lock()
	defer fsm.mu.Unlock()

	fsm.modelStatus[modelName] = ModelLoadStatus{
		IsLoading: false,
		IsLoaded:  success,
		LoadError: err,
		LoadTime:  loadTime,
	}

	if err != nil {
		log.Printf("❌ Fast Start: Failed to preload %s: %v", modelName, err)
	}
}

// IsModelPreloaded checks if a model is preloaded
func (fsm *FastStartManager) IsModelPreloaded(modelName string) bool {
	fsm.mu.RLock()
	defer fsm.mu.RUnlock()

	if status, exists := fsm.modelStatus[modelName]; exists {
		return status.IsLoaded
	}
	return false
}

// UpdateLastUsed updates the last used time for a model
func (fsm *FastStartManager) UpdateLastUsed(modelName string) {
	fsm.mu.Lock()
	defer fsm.mu.Unlock()

	if model, exists := fsm.preloadedModels[modelName]; exists {
		model.LastUsed = time.Now()
	}
}

// GetPreloadedModels returns a list of preloaded models
func (fsm *FastStartManager) GetPreloadedModels() []string {
	fsm.mu.RLock()
	defer fsm.mu.RUnlock()

	models := make([]string, 0, len(fsm.preloadedModels))
	for name := range fsm.preloadedModels {
		models = append(models, name)
	}
	return models
}

// AutoPreloadPopularModels preloads popular models based on usage patterns
func (fsm *FastStartManager) AutoPreloadPopularModels() {
	popularModels := []string{
		"qwen3:4b",
		"qwen3:8b",
		"qwen2.5:3b",
		"phi3:mini",
	}

	for _, model := range popularModels {
		if !fsm.IsModelPreloaded(model) {
			log.Printf("🚀 Fast Start: Auto-preloading popular model %s", model)
			fsm.PreloadModel(model)
		}
	}
}

// CleanupUnusedModels removes models that haven't been used recently
func (fsm *FastStartManager) CleanupUnusedModels(maxAge time.Duration) {
	fsm.mu.Lock()
	defer fsm.mu.Unlock()

	now := time.Now()
	for name, model := range fsm.preloadedModels {
		if now.Sub(model.LastUsed) > maxAge {
			delete(fsm.preloadedModels, name)
			delete(fsm.modelStatus, name)
			log.Printf("🧹 Fast Start: Unloaded unused model %s", name)
		}
	}
}

// StartBackgroundTasks starts background tasks for model management
func (fsm *FastStartManager) StartBackgroundTasks(ctx context.Context) {
	// Auto-preload popular models on startup
	fsm.AutoPreloadPopularModels()

	// Periodic cleanup
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				fsm.CleanupUnusedModels(30 * time.Minute)
			case <-ctx.Done():
				return
			}
		}
	}()
}

// GetStatus returns the current status of Fast Start
func (fsm *FastStartManager) GetStatus() map[string]interface{} {
	fsm.mu.RLock()
	defer fsm.mu.RUnlock()

	status := map[string]interface{}{
		"preloaded_count": len(fsm.preloadedModels),
		"models":          []map[string]interface{}{},
	}

	for name, model := range fsm.preloadedModels {
		modelInfo := map[string]interface{}{
			"name":      name,
			"loaded_at": model.LoadedAt,
			"last_used": model.LastUsed,
			"status":    model.WarmupStatus,
		}
		if loadStatus, exists := fsm.modelStatus[name]; exists {
			modelInfo["load_time_ms"] = loadStatus.LoadTime.Milliseconds()
		}
		status["models"] = append(status["models"].([]map[string]interface{}), modelInfo)
	}

	return status
}