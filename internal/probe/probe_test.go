package probe

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCheckAllReportsUpAndDegradedTargets(t *testing.T) {
	upSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer upSrv.Close()

	badSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer badSrv.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	client := &http.Client{Timeout: 2 * time.Second}
	results := CheckAll(ctx, client, []string{upSrv.URL, badSrv.URL})

	if results[0].Status != "UP" || results[0].HTTPCode != 200 {
		t.Fatalf("expected UP/200, got %+v", results[0])
	}
	if results[1].Status != "DEGRADED" || results[1].HTTPCode != 503 {
		t.Fatalf("expected DEGRADED/503, got %+v", results[1])
	}
}
