package database

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/nijoko/Coloide-telemetry/internal/config"
)

func TestGetDataBuildsFluxQuery(t *testing.T) {
	requestBodies := make(chan []byte, 1)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requestBodies <- body

		w.Header().Set("Content-Type", "text/csv")
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	db, err := New(&config.Config{
		InfluxURL:    server.URL,
		InfluxToken:  "test-token",
		InfluxOrg:    "coloi",
		InfluxBucket: "polynatural",
	})
	if err != nil {
		t.Fatalf("new influxdb: %v", err)
	}
	defer db.Close()

	inicio := time.Date(2026, 10, 1, 0, 0, 0, 0, time.UTC)
	fin := time.Date(2026, 10, 2, 0, 0, 0, 0, time.UTC)

	result, err := db.GetData(context.Background(), "REQ-COS-HID1-PSO", inicio, fin)
	if err != nil {
		t.Fatalf("get data: %v", err)
	}
	_ = result.Close()

	var request struct {
		Query  string         `json:"query"`
		Params map[string]any `json:"params"`
	}
	if err := json.Unmarshal(<-requestBodies, &request); err != nil {
		t.Fatalf("decode request body: %v", err)
	}

	if len(request.Params) != 0 {
		t.Errorf("expected no params, got %v", request.Params)
	}
	if strings.Contains(request.Query, "params.") {
		t.Errorf("query must not use unsupported params: %s", request.Query)
	}
	if !strings.Contains(request.Query, `from(bucket: "polynatural")`) {
		t.Errorf("missing bucket: %s", request.Query)
	}
	if !strings.Contains(request.Query, `range(start: time(v: "2026-10-01T00:00:00Z"), stop: time(v: "2026-10-02T00:00:00Z"))`) {
		t.Errorf("missing range: %s", request.Query)
	}
	if !strings.Contains(request.Query, `r["equipo_id"] == "REQ-COS-HID1-PSO"`) {
		t.Errorf("missing equipo_id filter: %s", request.Query)
	}
	if strings.Contains(request.Query, `r["topic"]`) {
		t.Errorf("equipo_id query must not filter by topic: %s", request.Query)
	}
}

func TestFluxStringEscapesValues(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{`kinco2/prueba2`, `"kinco2/prueba2"`},
		{`a"b`, `"a\"b"`},
		{`a\b`, `"a\\b"`},
		{"a\nb", `"a\nb"`},
		{`a${b}`, `"a\${b}"`},
	}

	for _, tt := range tests {
		if got := fluxString(tt.in); got != tt.want {
			t.Errorf("fluxString(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}
