// Package inference handles AI model inference
package inference

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Kenbark42/aether/internal/config"
	"github.com/rs/zerolog/log"
)

// Request represents an inference request
type Request struct {
	Context string                 `json:"context"`
	Query   string                 `json:"query"`
	Data    map[string]interface{} `json:"data"`
}

// Response represents an inference response
type Response struct {
	Decision         string                 `json:"decision"`
	Reason           string                 `json:"reason"`
	Severity         string                 `json:"severity,omitempty"`
	Recommendations  []string               `json:"recommendations,omitempty"`
	MetricsSummary   string                 `json:"metrics_summary,omitempty"`
	RootCause        string                 `json:"root_cause,omitempty"`
	AffectedServices []string               `json:"affected_services,omitempty"`
	Action           map[string]interface{} `json:"action,omitempty"`
}

// TGIParameters represents TGI generation parameters
type TGIParameters struct {
	MaxNewTokens int     `json:"max_new_tokens"`
	Temperature  float32 `json:"temperature,omitempty"`
	TopP         float32 `json:"top_p,omitempty"`
	TopK         int     `json:"top_k,omitempty"`
}

// TGIRequest represents a Text Generation Inference request
type TGIRequest struct {
	Inputs     string        `json:"inputs"`
	Parameters TGIParameters `json:"parameters"`
}

// TGIResponse represents a Text Generation Inference response
type TGIResponse struct {
	GeneratedText string `json:"generated_text"`
	Details       struct {
		FinishReason    string  `json:"finish_reason"`
		GeneratedTokens int     `json:"generated_tokens"`
		ElapsedTime     float64 `json:"elapsed_time"`
	} `json:"details"`
}

// AIInteraction represents a single AI request/response pair
type AIInteraction struct {
	Timestamp        time.Time              `json:"timestamp"`
	RequestID        string                 `json:"request_id"`
	Context          string                 `json:"context"`
	Query            string                 `json:"query"`
	InputData        map[string]interface{} `json:"input_data"`
	Response         string                 `json:"response"`
	Decision         string                 `json:"decision"`
	Severity         string                 `json:"severity,omitempty"`
	Reason           string                 `json:"reason,omitempty"`
	Recommendations  []string               `json:"recommendations,omitempty"`
	RootCause        string                 `json:"root_cause,omitempty"`
	AffectedServices []string               `json:"affected_services,omitempty"`
	ResponseTime     float64                `json:"response_time_seconds"`
	TokensUsed       int                    `json:"tokens_used"`
	Success          bool                   `json:"success"`
	Error            string                 `json:"error,omitempty"`
}

// Service manages AI inference
type Service struct {
	config     config.AIConfig
	httpClient *http.Client
	endpoint   string
	model      string
	
	// Statistics tracking
	mu    sync.RWMutex
	stats struct {
		TotalRequests       int64
		SuccessfulResponses int64
		FailedRequests      int64
		TotalResponseTime   float64
		TotalTokensUsed     int64
		LastRequestTime     time.Time
		AverageResponseTime float64
	}
	
	// Detailed history
	interactions []AIInteraction
}

// NewService creates a new inference service
func NewService(cfg config.AIConfig) (*Service, error) {
	// Create HTTP client with TLS support
	tr := &http.Transport{
		TLSClientConfig: &tls.Config{
			InsecureSkipVerify: true, // For self-signed certs
		},
	}
	
	client := &http.Client{
		Transport: tr,
		Timeout:   5 * time.Minute, // 5 minutes for complex queries
	}
	
	// Use Ollama endpoint from config or default
	endpoint := cfg.OllamaEndpoint
	if endpoint == "" {
		endpoint = "https://api.darkfoo.com:8001"
	}
	
	// Model is fixed for TGI bridge
	model := "gpt-oss:20b" // Fixed model name for the bridge
	
	service := &Service{
		config:     cfg,
		httpClient: client,
		endpoint:   endpoint,
		model:      model,
	}
	
	// Test connection to API
	if err := service.testConnection(); err != nil {
		log.Warn().Err(err).Msg("Failed to connect to API, will retry during operation")
	}
	
	return service, nil
}

// testConnection tests the connection to API
func (s *Service) testConnection() error {
	url := fmt.Sprintf("%s/health", s.endpoint)
	resp, err := s.httpClient.Get(url)
	if err != nil {
		return fmt.Errorf("failed to connect to API: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("API health check returned status %d", resp.StatusCode)
	}
	
	body, _ := ioutil.ReadAll(resp.Body)
	log.Info().Str("endpoint", s.endpoint).Str("health", string(body)).Msg("Successfully connected to TGI API")
	return nil
}

// Run starts the inference service
func (s *Service) Run(ctx context.Context, requests <-chan *Request, decisions chan<- interface{}) error {
	log.Info().
		Str("endpoint", s.endpoint).
		Str("model", s.model).
		Msg("Starting inference service with AI API")

	for {
		select {
		case <-ctx.Done():
			log.Info().Msg("Stopping inference service")
			return nil

		case req := <-requests:
			if req == nil {
				continue
			}

			// Process inference request
			go s.processRequest(ctx, req, decisions)
		}
	}
}

// processRequest handles a single inference request
func (s *Service) processRequest(ctx context.Context, req *Request, decisions chan<- interface{}) {
	startTime := time.Now()
	requestID := fmt.Sprintf("req_%d_%d", time.Now().Unix(), s.stats.TotalRequests)
	
	// Create interaction record
	interaction := AIInteraction{
		Timestamp: startTime,
		RequestID: requestID,
		Context:   req.Context,
		Query:     req.Query,
		InputData: req.Data,
	}
	
	// Track request
	s.mu.Lock()
	s.stats.TotalRequests++
	s.stats.LastRequestTime = startTime
	s.mu.Unlock()
	
	log.Debug().
		Str("request_id", requestID).
		Str("context", req.Context).
		Str("query", req.Query).
		Interface("data", req.Data).
		Msg("Processing inference request")
	
	// Build prompt for the AI
	prompt := s.buildPrompt(req)
	
	// Call AI API
	response, err := s.callAPI(ctx, prompt)
	if err != nil {
		log.Error().Err(err).Str("request_id", requestID).Msg("Failed to get AI response")
		interaction.Success = false
		interaction.Error = err.Error()
		s.recordInteraction(interaction)
		
		s.mu.Lock()
		s.stats.FailedRequests++
		s.mu.Unlock()
		return
	}
	
	// Calculate response time
	responseTime := time.Since(startTime).Seconds()
	
	// Parse AI response into a decision
	decision := s.parseResponse(response, req)
	
	// Update interaction record
	interaction.ResponseTime = responseTime
	interaction.Success = true
	interaction.Response = response
	interaction.Decision = decision.Decision
	interaction.Severity = decision.Severity
	interaction.Reason = decision.Reason
	interaction.Recommendations = decision.Recommendations
	interaction.RootCause = decision.RootCause
	interaction.AffectedServices = decision.AffectedServices
	
	// Send decision to policy engine
	select {
	case decisions <- decision:
		// Track successful response
		s.mu.Lock()
		s.stats.SuccessfulResponses++
		s.stats.TotalResponseTime += responseTime
		s.stats.AverageResponseTime = s.stats.TotalResponseTime / float64(s.stats.SuccessfulResponses)
		s.mu.Unlock()
		
		// Record the interaction
		s.recordInteraction(interaction)
		
		log.Info().
			Str("request_id", requestID).
			Interface("decision", decision.Decision).
			Float64("response_time", responseTime).
			Msg("AI inference completed")
	case <-ctx.Done():
		return
	}
}

// recordInteraction stores an AI interaction in history
func (s *Service) recordInteraction(interaction AIInteraction) {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.interactions = append(s.interactions, interaction)
	
	// Keep only last 100 interactions
	if len(s.interactions) > 100 {
		s.interactions = s.interactions[len(s.interactions)-100:]
	}
}

// getKeys helper function to get keys from a map
func getKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	return keys
}

// buildPrompt creates a prompt for the AI based on the request
func (s *Service) buildPrompt(req *Request) string {
	// Log data structure for debugging
	for key, value := range req.Data {
		log.Debug().Str("key", key).Str("type", fmt.Sprintf("%T", value)).Msg("Request data entry type")
	}
	
	// Extract memory percentage from nested structure
	var memPercent float64
	if memory, ok := req.Data["memory"].(map[string]interface{}); ok {
		if percent, ok := memory["MemUsedPercent"].(float64); ok {
			memPercent = percent
		}
	}
	
	// Extract CPU percentage - with detailed debugging
	var cpuPercent float64
	cpuRaw, cpuExists := req.Data["cpu"]
	if cpuExists {
		log.Debug().Str("cpu_raw_type", fmt.Sprintf("%T", cpuRaw)).Msg("Raw CPU data type")
		
		// Try to assert as map[string]interface{}
		if cpu, ok := cpuRaw.(map[string]interface{}); ok {
			// Look for usage_percent field
			if percentRaw, exists := cpu["usage_percent"]; exists {
				log.Debug().Str("percent_type", fmt.Sprintf("%T", percentRaw)).Interface("percent_value", percentRaw).Msg("usage_percent field")
				if percent, ok := percentRaw.(float64); ok {
					cpuPercent = percent
					log.Info().Float64("extracted_cpu", cpuPercent).Msg("Successfully extracted CPU percentage")
				}
			} else {
				log.Warn().Interface("cpu_keys", getKeys(cpu)).Msg("usage_percent not found in CPU data")
			}
		} else {
			log.Error().Str("actual_type", fmt.Sprintf("%T", cpuRaw)).Msg("CPU data is not map[string]interface{}")
		}
	} else {
		log.Error().Interface("available_keys", getKeys(req.Data)).Msg("CPU key not found in request data")
	}
	
	// Extract additional metrics for better decision making
	var diskIO, loadAvg float64
	var zombieCount int
	
	if disk, ok := req.Data["disk"].(map[string]interface{}); ok {
		diskIO, _ = disk["io_utilization_percent"].(float64)
	}
	
	if cpu, ok := req.Data["cpu"].(map[string]interface{}); ok {
		// Load average can be either []interface{} or [3]float64
		if load, ok := cpu["load_average"].([]interface{}); ok && len(load) > 0 {
			loadAvg, _ = load[0].(float64)
		} else if load, ok := cpu["load_average"].([3]float64); ok {
			loadAvg = load[0]
		}
	}
	
	if proc, ok := req.Data["processes"].(map[string]interface{}); ok {
		zombieCount, _ = proc["zombie_count"].(int)
	}
	
	// Extract resource analysis if available
	var contextInfo strings.Builder
	contextInfo.WriteString(fmt.Sprintf("System metrics:\n- CPU: %.1f%%\n- Memory: %.1f%%\n- Disk I/O: %.1f%%\n- Load Average: %.2f\n- Zombie Processes: %d\n\n",
		cpuPercent, memPercent, diskIO, loadAvg, zombieCount))
	
	// Add detailed resource analysis if available
	if analysis, ok := req.Data["resource_analysis"].(map[string]interface{}); ok {
		contextInfo.WriteString("DETAILED RESOURCE ANALYSIS:\n\n")
		
		// Top memory consumers
		if topMem, ok := analysis["top_memory_consumers"].([]interface{}); ok && len(topMem) > 0 {
			contextInfo.WriteString("Top Memory Consumers:\n")
			for i, proc := range topMem {
				if i >= 5 { break }
				if p, ok := proc.(map[string]interface{}); ok {
					name, _ := p["name"].(string)
					memMB := float64(0)
					if memBytes, ok := p["memory_rss_bytes"].(float64); ok {
						memMB = memBytes / (1024 * 1024)
					}
					memPct, _ := p["memory_percent"].(float64)
					cmd, _ := p["command"].(string)
					if len(cmd) > 50 {
						cmd = cmd[:50] + "..."
					}
					contextInfo.WriteString(fmt.Sprintf("  - %s: %.1fMB (%.1f%%) - %s\n", name, memMB, memPct, cmd))
				}
			}
		}
		
		// Memory by category
		if memByCat, ok := analysis["memory_by_category"].(map[string]interface{}); ok {
			contextInfo.WriteString("\nMemory Usage by Category:\n")
			for cat, bytes := range memByCat {
				if b, ok := bytes.(float64); ok && b > 0 {
					memMB := b / (1024 * 1024)
					contextInfo.WriteString(fmt.Sprintf("  - %s: %.1fMB\n", cat, memMB))
				}
			}
		}
		
		// Recently started processes
		if recent, ok := analysis["recently_started_processes"].([]interface{}); ok && len(recent) > 0 {
			contextInfo.WriteString("\nRecently Started Processes (last 5 min):\n")
			for i, proc := range recent {
				if i >= 5 { break }
				if p, ok := proc.(map[string]interface{}); ok {
					name, _ := p["name"].(string)
					cmd, _ := p["command"].(string)
					if len(cmd) > 50 {
						cmd = cmd[:50] + "..."
					}
					contextInfo.WriteString(fmt.Sprintf("  - %s: %s\n", name, cmd))
				}
			}
		}
		
		// Suspicious processes
		if suspicious, ok := analysis["suspicious_processes"].([]interface{}); ok && len(suspicious) > 0 {
			contextInfo.WriteString("\n⚠️ SUSPICIOUS PROCESSES DETECTED:\n")
			for _, proc := range suspicious {
				if p, ok := proc.(map[string]interface{}); ok {
					name, _ := p["name"].(string)
					pid, _ := p["pid"].(float64)
					contextInfo.WriteString(fmt.Sprintf("  - PID %d: %s\n", int(pid), name))
				}
			}
		}
		
		// Container processes
		if containers, ok := analysis["container_processes"].([]interface{}); ok && len(containers) > 0 {
			contextInfo.WriteString("\nContainer Processes:\n")
			containerMem := float64(0)
			for _, proc := range containers {
				if p, ok := proc.(map[string]interface{}); ok {
					if memBytes, ok := p["memory_rss_bytes"].(float64); ok {
						containerMem += memBytes
					}
				}
			}
			contextInfo.WriteString(fmt.Sprintf("  - Total: %d containers using %.1fMB\n", len(containers), containerMem/(1024*1024)))
		}
		
		// Process trees
		if trees, ok := analysis["process_tree_analysis"].(map[string]interface{}); ok && len(trees) > 0 {
			contextInfo.WriteString("\nMajor Process Trees:\n")
			for name, data := range trees {
				if tree, ok := data.(map[string]interface{}); ok {
					children, _ := tree["num_children"].(float64)
					memMB := float64(0)
					if memBytes, ok := tree["total_memory"].(float64); ok {
						memMB = memBytes / (1024 * 1024)
					}
					contextInfo.WriteString(fmt.Sprintf("  - %s: %d children, %.1fMB total\n", name, int(children), memMB))
				}
			}
		}
	}
	
	// Build the final prompt with actual metrics
	prompt := fmt.Sprintf(`%s

Current metrics: CPU usage is %.1f%%, Memory usage is %.1f%%

Based on this detailed system analysis, respond with ONLY valid JSON:
{
  "decision": "<one of: maintain|optimize|alert|scale>",
  "reason": "<specific explanation based on the detailed analysis>",
  "severity": "<one of: normal|warning|critical>",
  "recommendations": ["<specific action 1>", "<specific action 2>"],
  "metrics_summary": "<actual CPU and memory percentages from the analysis>",
  "root_cause": "<identify what's causing high resource usage if any>",
  "affected_services": ["<list affected services/processes>"]
}

Decision guidelines:
- "maintain": System healthy, no concerning patterns
- "optimize": Specific processes or categories consuming excessive resources  
- "alert": Critical issues, suspicious processes, or severe resource exhaustion
- "scale": Multiple services competing for resources

Analyze the SPECIFIC processes and patterns, not just percentages.
Respond with ONLY the JSON, no additional text.`, 
		contextInfo.String(), cpuPercent, memPercent)
	
	return prompt
}

// callAPI makes a request to the TGI API
func (s *Service) callAPI(ctx context.Context, prompt string) (string, error) {
	url := fmt.Sprintf("%s/generate", s.endpoint)
	
	reqBody := TGIRequest{
		Inputs: prompt,
		Parameters: TGIParameters{
			MaxNewTokens: 512,  // Reasonable default for analysis
			Temperature:  0.7,
			TopP:         0.95,
			TopK:         40,
		},
	}
	
	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}
	
	log.Debug().Str("url", url).Str("request", string(jsonData)).Msg("Calling TGI API")
	
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	
	req.Header.Set("Content-Type", "application/json")
	
	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call TGI API: %w", err)
	}
	defer resp.Body.Close()
	
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}
	
	log.Debug().Str("response", string(body)).Int("status", resp.StatusCode).Msg("TGI API response")
	
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("TGI API error (status %d): %s", resp.StatusCode, string(body))
	}
	
	var tgiResp TGIResponse
	if err := json.Unmarshal(body, &tgiResp); err != nil {
		return "", fmt.Errorf("failed to parse TGI response: %w", err)
	}
	
	// Check for empty response (common issue mentioned)
	if tgiResp.GeneratedText == "" {
		log.Warn().
			Str("finish_reason", tgiResp.Details.FinishReason).
			Int("generated_tokens", tgiResp.Details.GeneratedTokens).
			Msg("TGI returned empty response - model may need simpler prompt")
		return "maintain", nil // Default safe response
	}
	
	return tgiResp.GeneratedText, nil
}

// parseResponse parses the AI response into a structured decision
func (s *Service) parseResponse(aiResponse string, req *Request) *Response {
	// Try to parse as JSON
	var response Response
	
	// First try to extract JSON from the response (in case there's extra text)
	jsonStart := strings.Index(aiResponse, "{")
	jsonEnd := strings.LastIndex(aiResponse, "}")
	
	if jsonStart >= 0 && jsonEnd >= jsonStart {
		// Extract just the JSON portion
		jsonStr := aiResponse[jsonStart:jsonEnd+1]
		
		// Try to parse the extracted JSON
		if err := json.Unmarshal([]byte(jsonStr), &response); err != nil {
			log.Warn().
				Str("response", aiResponse).
				Err(err).
				Msg("Failed to parse AI JSON response, using default")
			response = Response{
				Decision: "maintain",
				Reason:   "Failed to parse AI response: " + aiResponse,
			}
		} else {
			log.Debug().
				Str("decision", response.Decision).
				Str("reason", response.Reason).
				Msg("Successfully parsed AI JSON response")
		}
	} else {
		// No JSON found in response
		log.Warn().Str("response", aiResponse).Msg("No JSON found in AI response, using default")
		response = Response{
			Decision: "maintain",
			Reason:   aiResponse,
		}
	}
	
	// Validate decision is one of the expected values
	validDecisions := map[string]bool{
		"maintain": true,
		"optimize": true,
		"alert":    true,
		"scale":    true,
	}
	
	if !validDecisions[response.Decision] {
		log.Warn().
			Str("decision", response.Decision).
			Msg("Invalid decision value, defaulting to maintain")
		response.Decision = "maintain"
	}
	
	// Add request context and parsed data to action field
	if response.Action == nil {
		response.Action = make(map[string]interface{})
	}
	response.Action["request_context"] = req.Context
	response.Action["recommendations"] = response.Recommendations
	
	return &response
}

// GetStats returns inference service statistics
func (s *Service) GetStats() map[string]interface{} {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	return map[string]interface{}{
		"total_requests":       s.stats.TotalRequests,
		"total_responses":      s.stats.SuccessfulResponses,
		"failed_requests":      s.stats.FailedRequests,
		"average_response_time": s.stats.AverageResponseTime,
		"total_tokens_used":    s.stats.TotalTokensUsed,
		"last_request_time":    s.stats.LastRequestTime,
	}
}

// GetInteractions returns recent AI interactions
func (s *Service) GetInteractions() []AIInteraction {
	s.mu.RLock()
	defer s.mu.RUnlock()
	
	// Return a copy to avoid race conditions
	result := make([]AIInteraction, len(s.interactions))
	copy(result, s.interactions)
	return result
}