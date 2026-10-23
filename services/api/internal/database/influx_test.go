package database

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/nijoko/Coloide-telemetry/internal/config"
)

func TestGetDataSendsFluxParams(t *testing.T) {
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

	result, err := db.GetData(context.Background(), "kinco2/prueba2", inicio, fin)
	if err != nil {
		t.Fatalf("get data: %v", err)
	}
	_ = result.Close()

	var request struct {
		Query  string            `json:"query"`
		Params map[string]string `json:"params"`
	}
	if err := json.Unmarshal(<-requestBodies, &request); err != nil {
		t.Fatalf("decode request body: %v", err)
	}

	if request.Params["bucket"] != "polynatural" {
		t.Errorf("bucket param = %q", request.Params["bucket"])
	}
	if request.Params["topic"] != "kinco2/prueba2" {
		t.Errorf("topic param = %q", request.Params["topic"])
	}
	if request.Params["inicio"] != "2026-10-01T00:00:00Z" {
		t.Errorf("inicio param = %q", request.Params["inicio"])
	}
	if request.Params["fin"] != "2026-10-02T00:00:00Z" {
		t.Errorf("fin param = %q", request.Params["fin"])
	}
}
