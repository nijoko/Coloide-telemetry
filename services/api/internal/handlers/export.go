package handlers

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	influxapi "github.com/influxdata/influxdb-client-go/v2/api"

	"github.com/nijoko/Coloide-telemetry/internal/database"
)

const exportTimeout = 120 * time.Second

var (
	fieldColumns = []string{"PH", "ORP", "TEMP", "CL", "FUN1", "FUN2", "APA", "FRU", "NVA", "NVC", "VOL", "H2O", "UPT", "EMG", "AGT"}
	csvHeader    = append([]string{"timestamp"}, fieldColumns...)
)

type Handler struct {
	DB *database.InfluxDB
}

func (h *Handler) ExportCSV(w http.ResponseWriter, r *http.Request) {
	params := r.URL.Query()
	equipoID := strings.TrimSpace(params.Get("equipo_id"))
	topic := strings.TrimSpace(params.Get("topic"))
	inicioRaw := strings.TrimSpace(params.Get("inicio"))
	finRaw := strings.TrimSpace(params.Get("fin"))

	switch {
	case equipoID == "" && topic == "":
		writeJSONError(w, http.StatusBadRequest, "el parámetro 'equipo_id' es obligatorio (o 'topic' para compatibilidad)")
		return
	case inicioRaw == "":
		writeJSONError(w, http.StatusBadRequest, "el parámetro 'inicio' es obligatorio")
		return
	case finRaw == "":
		writeJSONError(w, http.StatusBadRequest, "el parámetro 'fin' es obligatorio")
		return
	}

	inicio, err := time.Parse(time.RFC3339, inicioRaw)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "el parámetro 'inicio' debe tener formato ISO 8601 (RFC3339)")
		return
	}

	fin, err := time.Parse(time.RFC3339, finRaw)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, "el parámetro 'fin' debe tener formato ISO 8601 (RFC3339)")
		return
	}

	if !inicio.Before(fin) {
		writeJSONError(w, http.StatusBadRequest, "el parámetro 'inicio' debe ser anterior a 'fin'")
		return
	}

	identifier := equipoID
	if identifier == "" {
		identifier = topic
	}

	ctx, cancel := context.WithTimeout(r.Context(), exportTimeout)
	defer cancel()

	var result *influxapi.QueryTableResult
	if equipoID != "" {
		result, err = h.DB.GetData(ctx, equipoID, inicio, fin)
	} else {
		result, err = h.DB.GetDataByTopic(ctx, topic, inicio, fin)
	}
	if err != nil {
		slog.Error("influxdb query failed", "equipo", identifier, "error", err)
		writeJSONError(w, http.StatusInternalServerError, "no fue posible consultar los datos")
		return
	}
	defer result.Close()

	filename := fmt.Sprintf("telemetria_%s_%s.csv", sanitize(identifier), time.Now().UTC().Format("20060102T150405Z"))
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	writer := csv.NewWriter(w)
	if err := writer.Write(csvHeader); err != nil {
		slog.Error("failed to write csv header", "equipo", identifier, "error", err)
		return
	}

	rows := 0
	for result.Next() {
		record := result.Record()
		row := make([]string, 0, len(fieldColumns)+1)
		row = append(row, record.Time().UTC().Format(time.RFC3339Nano))
		for _, field := range fieldColumns {
			row = append(row, formatValue(record.ValueByKey(field)))
		}

		if err := writer.Write(row); err != nil {
			slog.Error("failed to write csv row", "equipo", identifier, "rows", rows, "error", err)
			return
		}
		rows++
	}

	if err := result.Err(); err != nil {
		slog.Error("influxdb stream failed", "equipo", identifier, "rows", rows, "error", err)
		return
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		slog.Error("failed to flush csv", "equipo", identifier, "rows", rows, "error", err)
		return
	}

	slog.Info("csv exported",
		"equipo", identifier,
		"inicio", inicio.UTC().Format(time.RFC3339),
		"fin", fin.UTC().Format(time.RFC3339),
		"rows", rows,
	)
}

func formatValue(value any) string {
	switch v := value.(type) {
	case nil:
		return ""
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case int64:
		return strconv.FormatInt(v, 10)
	case uint64:
		return strconv.FormatUint(v, 10)
	case time.Time:
		return v.UTC().Format(time.RFC3339Nano)
	default:
		return fmt.Sprint(v)
	}
}

func sanitize(value string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9':
			return r
		case r == '-' || r == '_' || r == '.':
			return r
		default:
			return '_'
		}
	}, value)
}

func writeJSONError(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": message})
}
