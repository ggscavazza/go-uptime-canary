package probe

import (
	"context"
	"net/http"
	"sync"
	"time"
)

// Result holds one synthetic probe measurement.
type Result struct {
	Target        string    `json:"target"`
	Status        string    `json:"status"`
	HTTPCode      int       `json:"http_code,omitempty"`
	LatencyMs     int64     `json:"latency_ms"`
	TLSDaysLeft   *int      `json:"tls_days_left,omitempty"`
	Error         string    `json:"error,omitempty"`
	CheckedAtTime time.Time `json:"checked_at"`
}

// Check executes a single HTTP GET probe honoring ctx timeout.
func Check(ctx context.Context, client *http.Client, target string) Result {
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return Result{Target: target, Status: "DOWN", Error: err.Error(), CheckedAtTime: time.Now().UTC()}
	}
	resp, err := client.Do(req)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return Result{Target: target, Status: "DOWN", LatencyMs: latency, Error: err.Error(), CheckedAtTime: time.Now().UTC()}
	}
	defer resp.Body.Close()

	var tlsDays *int
	if resp.TLS != nil && len(resp.TLS.PeerCertificates) > 0 {
		days := int(time.Until(resp.TLS.PeerCertificates[0].NotAfter).Hours() / 24)
		tlsDays = &days
	}

	status := "UP"
	if resp.StatusCode >= 400 {
		status = "DEGRADED"
	}
	return Result{
		Target:        target,
		Status:        status,
		HTTPCode:      resp.StatusCode,
		LatencyMs:     latency,
		TLSDaysLeft:   tlsDays,
		CheckedAtTime: time.Now().UTC(),
	}
}

// CheckAll probes all targets concurrently while preserving input order.
func CheckAll(ctx context.Context, client *http.Client, targets []string) []Result {
	results := make([]Result, len(targets))
	var wg sync.WaitGroup
	for i, target := range targets {
		wg.Add(1)
		go func(idx int, url string) {
			defer wg.Done()
			results[idx] = Check(ctx, client, url)
		}(i, target)
	}
	wg.Wait()
	return results
}
