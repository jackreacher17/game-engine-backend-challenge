package api

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"game-engine/internal/engine"
	"game-engine/internal/models"
)

type Server struct {
	Engine *engine.Engine
	mux    *http.ServeMux
}

func NewServer(e *engine.Engine) *Server {
	s := &Server{
		Engine: e,
		mux:    http.NewServeMux(),
	}

	// Routes
	s.mux.HandleFunc("/submit", s.handleSubmit)
	s.mux.HandleFunc("/metrics", s.handleMetrics)

	return s
}

func (s *Server) Run(addr string) {
	log.Printf("Server running on %s\n", addr)
	if err := http.ListenAndServe(addr, s.mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}

func (s *Server) handleSubmit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST allowed", http.StatusMethodNotAllowed)
		return
	}

	var submission models.Submission
	if err := json.NewDecoder(r.Body).Decode(&submission); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// forward to engine
	s.Engine.Submit(submission)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Submission received: user %d\n", submission.UserID)
}

func (s *Server) handleMetrics(w http.ResponseWriter, r *http.Request) {
	total, correct, winner := s.Engine.Metrics()
	w.Header().Set("Content-Type", "application/json")
	resp := map[string]interface{}{
		"total":   total,
		"correct": correct,
		"winner":  winner,
	}
	json.NewEncoder(w).Encode(resp)
}
