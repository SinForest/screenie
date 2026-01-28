package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"example.com/todo/screenie/internal/api"
	"example.com/todo/screenie/internal/helpers"
)

type Server struct {
	sockPath string
}

func (srv *Server) ListenAndServe() error {
	_ = os.Remove(srv.sockPath)
	l, err := net.Listen("unix", srv.sockPath)
	if err != nil {
		return fmt.Errorf("could not listen to %q: %w", srv.sockPath, err)
	}
	defer l.Close()
	defer os.Remove(srv.sockPath)
	if err := os.Chmod(srv.sockPath, 0o600); err != nil {
		return fmt.Errorf("could not alter rights on %q: %w", srv.sockPath, err)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/health", srv.Health)
	//TODO: more

	s := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 3 * time.Second,
	}

	log.Printf("listening on unix socket %q", srv.sockPath)

	return s.Serve(l)
}

func (srv *Server) Health(w http.ResponseWriter, r *http.Request) {
	err := writeJSON(w, 200, api.HealthResponse{true, "v0"})
	if err != nil {
		log.Println("sending health failed")
		http.Error(w, "sending health failed", http.StatusInternalServerError)
	}
}

func writeJSON(w http.ResponseWriter, status int, v any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	return json.NewEncoder(w).Encode(v)
}

func main() {
	srv := &Server{helpers.SocketPath("screenie")}
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server failed unexpected: %w", err)
	}
}
