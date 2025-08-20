package main

import (
	"log"
	"strings"
	"sync"
	"time"
)

// AutoOptimizer automatically selects the best model based on various factors
type AutoOptimizer struct {
	mu                sync.RWMutex
	modelPerformance  map[string]*ModelPerformance
	promptCategories  map[string]string
	categoryModelMap  map[string][]string
	userPreferences   map[string]*UserPreference
}

// ModelPerformance tracks performance metrics for each model
type ModelPerformance struct {
	ModelName       string
	AverageLatency  time.Duration
	AverageTokens   float64
	QualityScore    float64
	SuccessRate     float64
	TotalRequests   int64
	LastUsed        time.Time
	Categories      []string
	ContextWindow   int
	OptimalForShort bool
	OptimalForLong  bool
}

// UserPreference stores user-specific preferences
type UserPreference struct {
	PreferredModels []string
	QualityBias     float64 // 0.0 = speed, 1.0 = quality
	LastUpdated     time.Time
}

// NewAutoOptimizer creates a new auto optimizer
func NewAutoOptimizer() *AutoOptimizer {
	ao := &AutoOptimizer{
		modelPerformance: make(map[string]*ModelPerformance),
		promptCategories: make(map[string]string),
		categoryModelMap: make(map[string][]string),
		userPreferences:  make(map[string]*UserPreference),
	}

	// Initialize model performance data
	ao.initializeModelProfiles()

	return ao
}

// initializeModelProfiles sets up initial model profiles
func (ao *AutoOptimizer) initializeModelProfiles() {
	// Model profiles based on benchmarks and characteristics
	profiles := []ModelPerformance{
		{
			ModelName:       "qwen3:0.6b",
			AverageLatency:  50 * time.Millisecond,
			AverageTokens:   80,
			QualityScore:    0.65,
			SuccessRate:     0.95,
			Categories:      []string{"simple", "quick", "chat"},
			ContextWindow:   2048,
			OptimalForShort: true,
		},
		{
			ModelName:       "qwen3:1.7b",
			AverageLatency:  80 * time.Millisecond,
			AverageTokens:   70,
			QualityScore:    0.72,
			SuccessRate:     0.96,
			Categories:      []string{"general", "chat", "quick"},
			ContextWindow:   4096,
			OptimalForShort: true,
		},
		{
			ModelName:       "qwen3:4b",
			AverageLatency:  150 * time.Millisecond,
			AverageTokens:   60,
			QualityScore:    0.80,
			SuccessRate:     0.97,
			Categories:      []string{"general", "balanced", "chat"},
			ContextWindow:   8192,
			OptimalForShort: true,
			OptimalForLong:  true,
		},
		{
			ModelName:       "qwen3:8b",
			AverageLatency:  250 * time.Millisecond,
			AverageTokens:   50,
			QualityScore:    0.85,
			SuccessRate:     0.98,
			Categories:      []string{"quality", "reasoning", "analysis"},
			ContextWindow:   16384,
			OptimalForLong:  true,
		},
		{
			ModelName:       "qwen3:14b",
			AverageLatency:  400 * time.Millisecond,
			AverageTokens:   45,
			QualityScore:    0.88,
			SuccessRate:     0.98,
			Categories:      []string{"quality", "complex", "reasoning"},
			ContextWindow:   32768,
			OptimalForLong:  true,
		},
		{
			ModelName:       "qwen3-coder:30b",
			AverageLatency:  600 * time.Millisecond,
			AverageTokens:   40,
			QualityScore:    0.92,
			SuccessRate:     0.99,
			Categories:      []string{"code", "technical", "complex"},
			ContextWindow:   32768,
			OptimalForLong:  true,
		},
		{
			ModelName:       "mannix/jan-nano",
			AverageLatency:  180 * time.Millisecond,
			AverageTokens:   55,
			QualityScore:    0.78,
			SuccessRate:     0.96,
			Categories:      []string{"research", "long-context"},
			ContextWindow:   32768,
			OptimalForLong:  true,
		},
		{
			ModelName:       "yasserrmd/jan-nano-4b",
			AverageLatency:  200 * time.Millisecond,
			AverageTokens:   52,
			QualityScore:    0.79,
			SuccessRate:     0.96,
			Categories:      []string{"research", "ultra-long"},
			ContextWindow:   131072,
			OptimalForLong:  true,
		},
	}

	for _, profile := range profiles {
		p := profile // Copy to avoid reference issues
		ao.modelPerformance[profile.ModelName] = &p
		
		// Build category map
		for _, category := range profile.Categories {
			ao.categoryModelMap[category] = append(ao.categoryModelMap[category], profile.ModelName)
		}
	}
}

// SelectOptimalModel selects the best model for a given prompt
func (ao *AutoOptimizer) SelectOptimalModel(prompt string, userID string) string {
	ao.mu.RLock()
	defer ao.mu.RUnlock()

	// Analyze prompt characteristics
	promptLength := len(prompt)
	category := ao.categorizePrompt(prompt)
	
	// Get user preferences
	userPref := ao.userPreferences[userID]
	qualityBias := 0.5 // Default balanced
	if userPref != nil {
		qualityBias = userPref.QualityBias
	}

	// Score each model
	var bestModel string
	bestScore := 0.0

	for modelName, perf := range ao.modelPerformance {
		score := ao.calculateModelScore(perf, promptLength, category, qualityBias)
		
		if score > bestScore {
			bestScore = score
			bestModel = modelName
		}
	}

	// Fallback to default if no model selected
	if bestModel == "" {
		bestModel = "qwen3:4b"
	}

	log.Printf("🎯 Auto Optimizer: Selected %s for prompt (length: %d, category: %s, score: %.2f)", 
		bestModel, promptLength, category, bestScore)

	return bestModel
}

// calculateModelScore calculates a score for a model based on various factors
func (ao *AutoOptimizer) calculateModelScore(perf *ModelPerformance, promptLength int, category string, qualityBias float64) float64 {
	score := 0.0

	// Context window check
	if promptLength > perf.ContextWindow/2 {
		return 0.0 // Model can't handle this prompt well
	}

	// Length optimization
	if promptLength < 100 && perf.OptimalForShort {
		score += 0.2
	} else if promptLength > 1000 && perf.OptimalForLong {
		score += 0.2
	}

	// Category match
	for _, modelCategory := range perf.Categories {
		if modelCategory == category {
			score += 0.3
			break
		}
	}

	// Performance vs Quality trade-off
	speedScore := 1.0 - (float64(perf.AverageLatency) / float64(1000*time.Millisecond))
	qualityScore := perf.QualityScore

	// Apply user preference bias
	score += (1.0-qualityBias)*speedScore + qualityBias*qualityScore

	// Success rate bonus
	score += perf.SuccessRate * 0.1

	// Recency bonus (prefer recently used models)
	if time.Since(perf.LastUsed) < 5*time.Minute {
		score += 0.05
	}

	return score
}

// categorizePrompt categorizes a prompt based on its content
func (ao *AutoOptimizer) categorizePrompt(prompt string) string {
	lowerPrompt := strings.ToLower(prompt)

	// Code detection
	if strings.Contains(lowerPrompt, "code") || 
	   strings.Contains(lowerPrompt, "function") ||
	   strings.Contains(lowerPrompt, "implement") ||
	   strings.Contains(lowerPrompt, "debug") {
		return "code"
	}

	// Research/analysis
	if strings.Contains(lowerPrompt, "analyze") ||
	   strings.Contains(lowerPrompt, "research") ||
	   strings.Contains(lowerPrompt, "explain") ||
	   strings.Contains(lowerPrompt, "compare") {
		return "analysis"
	}

	// Simple chat
	if len(prompt) < 50 {
		return "simple"
	}

	// Long context
	if len(prompt) > 2000 {
		return "long-context"
	}

	return "general"
}

// UpdateModelPerformance updates performance metrics after a request
func (ao *AutoOptimizer) UpdateModelPerformance(modelName string, latency time.Duration, tokensGenerated int, success bool) {
	ao.mu.Lock()
	defer ao.mu.Unlock()

	perf, exists := ao.modelPerformance[modelName]
	if !exists {
		perf = &ModelPerformance{
			ModelName: modelName,
		}
		ao.modelPerformance[modelName] = perf
	}

	// Update metrics with exponential moving average
	alpha := 0.1 // Smoothing factor
	perf.AverageLatency = time.Duration(float64(perf.AverageLatency)*(1-alpha) + float64(latency)*alpha)
	perf.AverageTokens = perf.AverageTokens*(1-alpha) + float64(tokensGenerated)*alpha
	
	perf.TotalRequests++
	perf.LastUsed = time.Now()
	
	if success {
		perf.SuccessRate = perf.SuccessRate*(1-alpha) + alpha
	} else {
		perf.SuccessRate = perf.SuccessRate * (1 - alpha)
	}
}

// SetUserPreference sets user preference for quality vs speed
func (ao *AutoOptimizer) SetUserPreference(userID string, qualityBias float64) {
	ao.mu.Lock()
	defer ao.mu.Unlock()

	if qualityBias < 0 {
		qualityBias = 0
	} else if qualityBias > 1 {
		qualityBias = 1
	}

	ao.userPreferences[userID] = &UserPreference{
		QualityBias: qualityBias,
		LastUpdated: time.Now(),
	}
}

// GetOptimizationStats returns optimization statistics
func (ao *AutoOptimizer) GetOptimizationStats() map[string]interface{} {
	ao.mu.RLock()
	defer ao.mu.RUnlock()

	stats := map[string]interface{}{
		"models_tracked":   len(ao.modelPerformance),
		"categories":       len(ao.categoryModelMap),
		"user_preferences": len(ao.userPreferences),
		"model_stats":      []map[string]interface{}{},
	}

	for name, perf := range ao.modelPerformance {
		modelStat := map[string]interface{}{
			"name":            name,
			"avg_latency_ms":  perf.AverageLatency.Milliseconds(),
			"avg_tokens":      perf.AverageTokens,
			"quality_score":   perf.QualityScore,
			"success_rate":    perf.SuccessRate,
			"total_requests":  perf.TotalRequests,
			"last_used":       perf.LastUsed,
		}
		stats["model_stats"] = append(stats["model_stats"].([]map[string]interface{}), modelStat)
	}

	return stats
}

// GetRecommendedModelsForUser returns recommended models for a user
func (ao *AutoOptimizer) GetRecommendedModelsForUser(userID string) []string {
	ao.mu.RLock()
	defer ao.mu.RUnlock()

	userPref := ao.userPreferences[userID]
	if userPref == nil {
		// Return balanced models for new users
		return []string{"qwen3:4b", "qwen3:8b", "qwen2.5:3b"}
	}

	// Sort models by user preference
	type modelScore struct {
		name  string
		score float64
	}

	scores := []modelScore{}
	for name, perf := range ao.modelPerformance {
		score := (1.0-userPref.QualityBias)*(1.0-float64(perf.AverageLatency)/float64(time.Second)) + 
		         userPref.QualityBias*perf.QualityScore
		scores = append(scores, modelScore{name: name, score: score})
	}

	// Sort by score and return top 3
	// Simple bubble sort for small dataset
	for i := 0; i < len(scores); i++ {
		for j := i + 1; j < len(scores); j++ {
			if scores[j].score > scores[i].score {
				scores[i], scores[j] = scores[j], scores[i]
			}
		}
	}

	recommendations := []string{}
	for i := 0; i < 3 && i < len(scores); i++ {
		recommendations = append(recommendations, scores[i].name)
	}

	return recommendations
}