package server

import (
	"fmt"
	"math/rand"
	"net/http"
	"time"

	"github.com/eightuponatime/nsp/internal/buffer"
	"github.com/eightuponatime/nsp/internal/metrics"
	"github.com/eightuponatime/nsp/internal/storage"
	"github.com/eightuponatime/nsp/pkg/logger"
)

type Server struct {
	port     int
	keyStore storage.KeyStore
	buffer   *buffer.Buffer
	metrics  *metrics.Metrics

	mu1 float64
	mu2 float64
	mu3 float64
}

func New(port int, ks storage.KeyStore, bufferSize int, mu1, mu2, mu3 float64) *Server {
	return &Server{
		port:     port,
		keyStore: ks,
		buffer:   buffer.New(bufferSize),
		metrics:  metrics.New(),
		mu1:      mu1,
		mu2:      mu2,
		mu3:      mu3,
	}
}
func (s *Server) Start() error {
	s.setupRoutes()

	addr := fmt.Sprintf(":%d", s.port)
	logger.Infof("Server starting on %s", addr)
	logger.Infof("SIAO parameters: µ1=%.2f, µ2=%.2f, µ3=%.2f, buffer=%d",
		s.mu1, s.mu2, s.mu3, s.buffer.Capacity())

	server := &http.Server{
		Addr:         addr,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	return server.ListenAndServe()
}

func (s *Server) setupRoutes() {
	http.HandleFunc("/process", s.loggingMiddleware(s.handleProcess))
	http.HandleFunc("/metrics", s.loggingMiddleware(s.handleMetrics))

	logger.Info("Routes configured")
}

func (s *Server) getServiceTime(mu float64) time.Duration {
	avgTime := 1.0 / mu

	expValue := rand.ExpFloat64()
	serviceTime := expValue * avgTime * float64(time.Second)
	maxTime := 5.0 * avgTime * float64(time.Second)

	if serviceTime > maxTime {
		serviceTime = maxTime
	}

	return time.Duration(serviceTime)
}
