package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/ggscavazza/go-uptime-canary/internal/probe"
)

func main() {
	rawTargets := os.Getenv("TARGETS")
	if rawTargets == "" {
		rawTargets = "https://api.github.com,https://go.dev"
	}
	targets := strings.Split(rawTargets, ",")
	for i := range targets {
		targets[i] = strings.TrimSpace(targets[i])
	}

	client := &http.Client{Timeout: 5 * time.Second}
	var mu sync.RWMutex
	latest := []probe.Result{}

	runCheck := func() []probe.Result {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		res := probe.CheckAll(ctx, client, targets)
		mu.Lock()
		latest = res
		mu.Unlock()
		return res
	}

	go func() {
		runCheck()
		ticker := time.NewTicker(15 * time.Second)
		defer ticker.Stop()
		for range ticker.C {
			runCheck()
		}
	}()

	mux := http.NewServeMux()
	mux.Handle("/", http.FileServer(http.Dir("web")))
	mux.HandleFunc("/api/v1/status", func(w http.ResponseWriter, _ *http.Request) {
		mu.RLock()
		defer mu.RUnlock()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(latest)
	})
	mux.HandleFunc("/api/v1/stream", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/event-stream")
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Connection", "keep-alive")
		flusher, ok := w.(http.Flusher)
		if !ok {
			http.Error(w, "streaming unsupported", http.StatusInternalServerError)
			return
		}
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()

		send := func() {
			mu.RLock()
			data, _ := json.Marshal(latest)
			mu.RUnlock()
			_, _ = fmt.Fprintf(w, "event: status\ndata: %s\n\n", data)
			flusher.Flush()
		}
		send()
		for {
			select {
			case <-r.Context().Done():
				return
			case <-ticker.C:
				send()
			}
		}
	})

	addr := os.Getenv("LISTEN_ADDR")
	if addr == "" {
		addr = ":8091"
	}
	log.Printf("go-uptime-canary listening on http://localhost%s", addr)
	log.Fatal(http.ListenAndServe(addr, mux))
}
