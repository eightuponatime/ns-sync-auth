package server

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// request through all 3 phases
func (s *Server) handleProcess(w http.ResponseWriter, r *http.Request) {
	corsMiddleware(w)

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	startTime := time.Now()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "Bad request", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()

	var req struct {
		ClientID string `json:"client_id"`
	}

	fmt.Println("body as string", string(body))

	if err := json.Unmarshal(body, &req); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	s.metrics.IncrementTotal()

	// ===== (µ1) =====
	phase1Start := time.Now()

	if !s.keyStore.ClientExists(req.ClientID) {
		s.metrics.IncrementBlocked()
		respondError(w, "Client not found", http.StatusNotFound)
		return
	}

	time.Sleep(s.getServiceTime(s.mu1))

	phase1Duration := time.Since(phase1Start)
	s.metrics.RecordPhase1(phase1Duration)

	// ===== BUFFER =====
	if err := s.buffer.TryAdd(); err != nil {
		// (Pββ1)
		s.metrics.IncrementBlocked()
		s.metrics.RecordBufferSize(s.buffer.Size())

		respondError(w, "Buffer overflow - request blocked", http.StatusServiceUnavailable)
		return
	}

	s.metrics.RecordBufferSize(s.buffer.Size())

	// ===== (µ2) =====
	phase2Start := time.Now()

	time.Sleep(s.getServiceTime(s.mu2))

	s.buffer.Remove()

	phase2Duration := time.Since(phase2Start)
	s.metrics.RecordPhase2(phase2Duration)

	// ===== (µ3) =====
	phase3Start := time.Now()

	time.Sleep(s.getServiceTime(s.mu3))

	phase3Duration := time.Since(phase3Start)
	s.metrics.RecordPhase3(phase3Duration)

	totalDuration := time.Since(startTime)
	s.metrics.RecordTotal(totalDuration)

	response := map[string]interface{}{
		"status":         "success",
		"client_id":      req.ClientID,
		"phase1_time_ms": phase1Duration.Milliseconds(),
		"phase2_time_ms": phase2Duration.Milliseconds(),
		"phase3_time_ms": phase3Duration.Milliseconds(),
		"total_time_ms":  totalDuration.Milliseconds(),
		"buffer_size":    s.buffer.Size(),
	}

	respondJSON(w, response, http.StatusOK)
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	corsMiddleware(w)

	snapshot := s.metrics.GetSnapshot()
	respondJSON(w, snapshot, http.StatusOK)
}

func respondJSON(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}

func respondError(w http.ResponseWriter, message string, statusCode int) {
	respondJSON(w, map[string]string{"error": message}, statusCode)
}
