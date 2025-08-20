package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"
)

// CustomModel represents a user-defined model configuration
type CustomModel struct {
	Name        string            `json:"name"`
	DisplayName string            `json:"display_name"`
	Type        string            `json:"type"` // ollama, pytorch, onnx, coreml
	Path        string            `json:"path"`
	Parameters  map[string]string `json:"parameters"`
	License     string            `json:"license"`
	AddedAt     string            `json:"added_at"`
}

// ModelsConfig manages custom model configurations
type ModelsConfig struct {
	mu           sync.RWMutex
	CustomModels []CustomModel `json:"custom_models"`
	configPath   string
}

// NewModelsConfig creates a new models configuration manager
func NewModelsConfig() (*ModelsConfig, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	configDir := filepath.Join(homeDir, ".quicpair")
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return nil, err
	}

	configPath := filepath.Join(configDir, "models.json")
	mc := &ModelsConfig{
		configPath:   configPath,
		CustomModels: []CustomModel{},
	}

	// Load existing config if it exists
	if _, err := os.Stat(configPath); err == nil {
		if err := mc.Load(); err != nil {
			return nil, err
		}
	} else {
		// Create default config
		if err := mc.Save(); err != nil {
			return nil, err
		}
	}

	return mc, nil
}

// Load reads the configuration from disk
func (mc *ModelsConfig) Load() error {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	data, err := ioutil.ReadFile(mc.configPath)
	if err != nil {
		return err
	}

	return json.Unmarshal(data, &mc.CustomModels)
}

// Save writes the configuration to disk
func (mc *ModelsConfig) Save() error {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	data, err := json.MarshalIndent(mc.CustomModels, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(mc.configPath, data, 0644)
}

// AddModel adds a new custom model
func (mc *ModelsConfig) AddModel(model CustomModel) error {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	// Check if model already exists
	for i, m := range mc.CustomModels {
		if m.Name == model.Name {
			// Update existing model
			mc.CustomModels[i] = model
			return mc.Save()
		}
	}

	// Add new model
	mc.CustomModels = append(mc.CustomModels, model)
	return mc.Save()
}

// RemoveModel removes a custom model
func (mc *ModelsConfig) RemoveModel(name string) error {
	mc.mu.Lock()
	defer mc.mu.Unlock()

	for i, m := range mc.CustomModels {
		if m.Name == name {
			mc.CustomModels = append(mc.CustomModels[:i], mc.CustomModels[i+1:]...)
			return mc.Save()
		}
	}

	return fmt.Errorf("model not found: %s", name)
}

// GetModels returns all custom models
func (mc *ModelsConfig) GetModels() []CustomModel {
	mc.mu.RLock()
	defer mc.mu.RUnlock()

	models := make([]CustomModel, len(mc.CustomModels))
	copy(models, mc.CustomModels)
	return models
}