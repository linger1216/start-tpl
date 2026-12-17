package datasystem

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCheckHTTPSourceHealth(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/bad" {
			http.Error(w, "boom", http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(`{"rows":[]}`))
	}))
	defer server.Close()

	healthy := Source{SourceType: SourceTypeHTTP, Config: SourceConfig{HTTP: &HTTPSource{URL: server.URL + "/ok"}}}
	if status, message := checkSourceHealth(context.Background(), healthy); status != SourceHealthHealthy || message != "" {
		t.Fatalf("healthy status=%q message=%q", status, message)
	}
	unhealthy := Source{SourceType: SourceTypeHTTP, Config: SourceConfig{HTTP: &HTTPSource{URL: server.URL + "/bad"}}}
	if status, message := checkSourceHealth(context.Background(), unhealthy); status != SourceHealthUnhealthy || message == "" {
		t.Fatalf("unhealthy status=%q message=%q", status, message)
	}
	invalid := Source{SourceType: SourceTypeHTTP, Config: SourceConfig{HTTP: &HTTPSource{}}}
	if status, message := checkSourceHealth(context.Background(), invalid); status != SourceHealthUnhealthy || message == "" {
		t.Fatalf("invalid status=%q message=%q", status, message)
	}
}

func TestCheckDatabaseSourceHealthReportsConfigError(t *testing.T) {
	source := Source{SourceType: SourceTypeDatabase, Config: SourceConfig{Database: &DatabaseSource{}}}
	if status, message := checkSourceHealth(context.Background(), source); status != SourceHealthUnhealthy || message == "" {
		t.Fatalf("status=%q message=%q", status, message)
	}
}
