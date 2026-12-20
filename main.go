// SPDX-License-Identifier: AGPL-3.0-or-later

// lionchief-controller is a small HTTP API that drives a Lionel LionChief
// train over Bluetooth Low Energy.
package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	_ "time/tzdata" // the image is FROM scratch; this makes TZ work
)

// version is set at build time with -ldflags "-X main.version=v1.2.3".
var version = "dev"

const maxBodyBytes = 64 << 10

type server struct {
	// mu serializes requests: the train takes one connection at a time.
	mu      sync.Mutex
	connect func(mac string) (*LionchiefController, error)
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /commands/{mac_address}", s.handleCommands)
	mux.HandleFunc("GET /health", handleHealth)
	mux.HandleFunc("GET /version", handleVersion)
	return mux
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Warn("Writing response failed", "error", err)
	}
}

func handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]string{"status": "healthy"})
}

func handleVersion(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]string{"version": version})
}

func (s *server) handleCommands(w http.ResponseWriter, r *http.Request) {
	mac := r.PathValue("mac_address")
	if _, err := parseMAC(mac); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	var body struct {
		Commands []map[string]any `json:"commands"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes)).Decode(&body); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	// Check every command before touching the train, so a typo halfway
	// through a sequence can't leave it running.
	steps, err := compile(body.Commands)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	slog.Info("Running commands", "mac_address", mac, "commands", body.Commands)
	controller, err := s.connect(mac)
	if err != nil {
		slog.Error("Failed to connect", "error", err)
		http.Error(w, fmt.Sprintf("Failed to connect to train: %v", err), http.StatusInternalServerError)
		return
	}
	defer controller.Close()

	for i, run := range steps {
		if err := run(controller); err != nil {
			slog.Error("Command failed", "command", body.Commands[i], "error", err)
			http.Error(w, fmt.Sprintf("Command execution failed: %v", err), http.StatusInternalServerError)
			return
		}
	}

	w.Header().Set("Content-Type", "text/plain")
	fmt.Fprint(w, "OK")
}

func newHTTPServer(port string, connect func(string) (*LionchiefController, error)) *http.Server {
	if port == "" {
		port = "8080"
	}
	s := &server{connect: connect}
	return &http.Server{Addr: ":" + port, Handler: s.routes(), ReadHeaderTimeout: 10 * time.Second}
}

// run serves until the server fails.
func run(port string) error {
	srv := newHTTPServer(port, NewLionchiefController)
	slog.Info("Server starting", "addr", srv.Addr, "version", version)
	return srv.ListenAndServe()
}

func main() {
	if err := run(os.Getenv("PORT")); err != nil {
		slog.Error("Server failed", "error", err)
		os.Exit(1)
	}
}
