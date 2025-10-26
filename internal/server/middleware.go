package server

import (
	"net/http"
	"time"

	"github.com/eightuponatime/nsp/pkg/logger"
)

func (s *Server) loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		logger.Infof("Started %s %s", r.Method, r.URL.Path)

		next(w, r)

		duration := time.Since(start)
		logger.Infof("Completed %s %s in %v", r.Method, r.URL.Path, duration)
	}
}

func corsMiddleware(w http.ResponseWriter) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
}
