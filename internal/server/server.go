package server

import (
	"context"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/csutorasa/icon-metrics/internal/metrics/prometheus"
)

// HTTP server
type IconMetricsServer interface {
	io.Closer
	// Starts to listen and serve.
	// Accepts and optional listener. If omitted the server address will be used instead.
	Start(l net.Listener) error
	// Stops serving and listening.
	Stop(context context.Context) error
	// Sets the server status.
	SetStatus(status ServerStatus)
}

type iconMetricsServer struct {
	server         *http.Server
	status         ServerStatus
	metricsHandler http.Handler
}

// Creates a new server with the given port.
func NewIconMetricsServer(port int) IconMetricsServer {
	server := &iconMetricsServer{
		metricsHandler: prometheus.PrometheusHandler(),
		status:         ServerStatusStarting,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /metrics", server.metricsHandlerFunc)
	mux.HandleFunc("GET /status", server.statusHandlerFunc)
	if port < 0 {
		server.server = &http.Server{
			Handler:        mux,
			ReadTimeout:    10 * time.Second,
			WriteTimeout:   10 * time.Second,
			MaxHeaderBytes: 1 << 20,
		}
	} else {
		server.server = &http.Server{
			Addr:           fmt.Sprintf(":%d", port),
			Handler:        mux,
			ReadTimeout:    10 * time.Second,
			WriteTimeout:   10 * time.Second,
			MaxHeaderBytes: 1 << 20,
		}
	}
	return server
}

func newIconMetricsServer(address string) IconMetricsServer {
	server := &iconMetricsServer{
		metricsHandler: prometheus.PrometheusHandler(),
		status:         ServerStatusStarting,
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /metrics", server.metricsHandlerFunc)
	mux.HandleFunc("GET /status", server.statusHandlerFunc)
	server.server = &http.Server{
		Addr:           address,
		Handler:        mux,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
	return server
}

func (s *iconMetricsServer) Start(l net.Listener) error {
	if l == nil {
		if s.server.Addr == "" {
			return fmt.Errorf("missing listener and server address")
		}
		ln, err := net.Listen("tcp", s.server.Addr)
		if err != nil {
			return err
		}
		l = ln
	}
	go func() {
		s.server.Serve(l)
	}()
	return nil
}

func (s *iconMetricsServer) Stop(context context.Context) error {
	return s.server.Shutdown(context)
}

func (s *iconMetricsServer) Close() error {
	return s.server.Close()
}
