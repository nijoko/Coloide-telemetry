package handlers

import (
	"bytes"
	"context"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	influxapi "github.com/influxdata/influxdb-client-go/v2/api"

	"github.com/nijoko/Coloide-telemetry/internal/database"
	"github.com/nijoko/Coloide-telemetry/internal/report"
)

const exportTimeout = 120 * time.Second

var (
	fieldColumns = []string{"PH", "ORP", "TEMP", "CL", "FUN1", "FUN2", "APA", "FRU", "NVA", "NVC", "VOL", "H2O", "UPT", "EMG", "AGT"}
	csvHeader    = append([]string{"timestamp"}, fieldColumns...)
)

type exportFormat struct {
	comma       rune
	extension   string
	contentType string
}

type Handler struct {
	DB *database.InfluxDB
}

func (h *Handler) Export(w http.ResponseWriter, r *http.Request) {
	format := strings.ToLower(strings.TrimSpace(queryValue(r, "formato")))
	if format == "" {
		format = strings.ToLower(strings.TrimSpace(queryValue(r, "format")))
	}

	switch format {
	case "pdf":
		h.ExportPDF(w, r)
	case "", "csv", "tsv", "psv", "excel":
		h.exportDelimited(w, r, format)
	default:
		writeJSONError(w, http.StatusBadRequest, "el parámetro 'formato' debe ser csv, tsv, psv, excel o pdf")
	}
}

func (h *Handler) ExportPDF(w http.ResponseWriter, r *http.Request) {
	equipoID := strings.TrimSpace(queryValue(r, "equipo_id"))
	topic := strings.TrimSpace(queryValue(r, "topic"))
	if equipoID == "" && topic == "" {
		equipoID = "REQ-COS-HID1-PSO"
	}
	identifier := equipoID
	if identifier == "" {
		identifier = topic
	}

	fin := time.Now().UTC()
	if raw := strings.TrimSpace(queryValue(r, "fin")); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "el parámetro 'fin' debe tener formato ISO 8601 (RFC3339)")
			return
		}
		fin = parsed
	}

	inicio := fin.Add(-24 * time.Hour)
	if raw := strings.TrimSpace(queryValue(r, "inicio")); raw != "" {
		parsed, err := time.Parse(time.RFC3339, raw)
		if err != nil {
			writeJSONError(w, http.StatusBadRequest, "el parámetro 'inicio' debe tener formato ISO 8601 (RFC3339)")
			return
		}
		inicio = parsed
	}

	if !inicio.Before(fin) {
		writeJSONError(w, http.StatusBadRequest, "el parámetro 'inicio' debe ser anterior a 'fin'")
		return
	}

	if h.DB == nil {
		writeJSONError(w, http.StatusServiceUnavailable, "la base de datos no está configurada")
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), exportTimeout)
	defer cancel()

	var (
		result *influxapi.QueryTableResult
		err    error
	)
	if equipoID != "" {
		result, err = h.DB.GetData(ctx, equipoID, inicio, fin)
	} else {
		result, err = h.DB.GetDataByTopic(ctx, topic, inicio, fin)
	}
	if err != nil {
		slog.Error("influxdb query failed for pdf", "equipo", identifier, "error", err)
		writeJSONError(w, http.StatusInternalServerError, "no fue posible consultar los datos")
		return
	}
	defer result.Close()

	samples := make([]report.Sample, 0)
	for result.Next() {
		record := result.Record()
		values := make(map[string]float64, 5)
		for _, field := range []string{"PH", "ORP", "TEMP", "CL", "VOL"} {
			if value, ok := numericValue(record.ValueByKey(field)); ok {
				values[field] = value
			}
		}
		if _, ok := values["CL"]; !ok {
			if value, ok := numericValue(record.ValueByKey("PPM")); ok {
				values["CL"] = value
			}
		}
		if len(values) > 0 {
			samples = append(samples, report.Sample{Time: record.Time(), Values: values})
		}
	}
	if err := result.Err(); err != nil {
		slog.Error("influxdb stream failed for pdf", "equipo", equipoID, "error", err)
		writeJSONError(w, http.StatusInternalServerError, "no fue posible leer los datos")
		return
	}
	if len(samples) == 0 {
		writeJSONError(w, http.StatusNotFound, "no hay datos para el equipo y rango indicados")
		return
	}

	emission := fin
	if loc, err := time.LoadLocation("America/Santiago"); err == nil {
		emission = fin.In(loc)
	}

	data := report.DefaultData()
	data.Lot = fmt.Sprintf("REQ-%s-HID1", emission.Format("2006-01-02"))
	data.Species = "No informado"
	data.Variety = "No informado"
	data.Product = "No informado"
	data.Client = "No informado"
	data.Destination = "No informado"
	data.Producer = "No informado"
	data.GGN = "No informado"
	data.Harvest = "No informado"
	data.Guide = "No informado"
	data.ProcessedKg = 0
	data.Emission = emission

	override := func(field string, target *string) {
		if value := strings.TrimSpace(queryValue(r, field)); value != "" {
			*target = value
		}
	}
	override("lote", &data.Lot)
	override("especie", &data.Species)
	override("variedad", &data.Variety)
	override("cliente", &data.Client)
	override("destino", &data.Destination)
	override("productor", &data.Producer)
	override("ggn", &data.GGN)
	override("cosecha", &data.Harvest)
	override("guia", &data.Guide)
	if raw := strings.TrimSpace(queryValue(r, "kg")); raw != "" {
		if kg, err := strconv.Atoi(raw); err == nil && kg >= 0 {
			data.ProcessedKg = kg
		}
	}
	data.Product = strings.TrimSpace(data.Species + " " + data.Variety)

	data = report.BuildFromSamples(data, identifier, samples)
	data.VerificationCode = report.VerificationCode(data.Lot, identifier, samples)

	var buf bytes.Buffer
	if err := report.RenderPDF(&buf, data); err != nil {
		slog.Error("pdf report generation failed", "lote", data.Lot, "equipo", equipoID, "error", err)
		writeJSONError(w, http.StatusInternalServerError, "no fue posible generar el reporte PDF")
		return
	}

	filename := fmt.Sprintf("reporte_trazabilidad_%s_%s.pdf", sanitize(data.Lot), time.Now().UTC().Format("20060102T150405Z"))
	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Content-Length", strconv.Itoa(buf.Len()))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(buf.Bytes()); err != nil {
		slog.Error("failed to write pdf report", "lote", data.Lot, "equipo", equipoID, "error", err)
		return
	}

	slog.Info("pdf report exported", "lote", data.Lot, "equipo", identifier, "rows", len(samples), "bytes", buf.Len())
}

func (h *Handler) exportDelimited(w http.ResponseWriter, r *http.Request, format string) {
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

	exportFormat, err := delimiterFor(r, format)
	if err != nil {
		writeJSONError(w, http.StatusBadRequest, err.Error())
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

	filename := fmt.Sprintf("telemetria_%s_%s.%s", sanitize(identifier), time.Now().UTC().Format("20060102T150405Z"), exportFormat.extension)
	w.Header().Set("Content-Type", exportFormat.contentType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")

	writer := csv.NewWriter(w)
	writer.Comma = exportFormat.comma
	if err := writer.Write(csvHeader); err != nil {
		slog.Error("failed to write export header", "equipo", identifier, "error", err)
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
			slog.Error("failed to write export row", "equipo", identifier, "rows", rows, "error", err)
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
		slog.Error("failed to flush export", "equipo", identifier, "rows", rows, "error", err)
		return
	}

	slog.Info("delimited export",
		"equipo", identifier,
		"inicio", inicio.UTC().Format(time.RFC3339),
		"fin", fin.UTC().Format(time.RFC3339),
		"rows", rows,
		"separator", string(exportFormat.comma),
		"extension", exportFormat.extension,
	)
}

func delimiterFor(r *http.Request, format string) (exportFormat, error) {
	raw := queryValue(r, "separador")
	if raw != "" {
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "coma", "comma":
			return formatForSeparator(',')
		case "punto_y_coma", "punto-y-coma", "semicolon", "semi":
			return formatForSeparator(';')
		case "tab", "tabulador", "\\t":
			return formatForSeparator('\t')
		case "pipe", "barra", "\\|":
			return formatForSeparator('|')
		}

		if utf8.RuneCountInString(raw) != 1 {
			return exportFormat{}, fmt.Errorf("el parámetro 'separador' debe ser un único carácter")
		}

		separator, _ := utf8.DecodeRuneInString(raw)
		return formatForSeparator(separator)
	}

	switch format {
	case "tsv":
		return formatForSeparator('\t')
	case "psv":
		return formatForSeparator('|')
	case "excel":
		return formatForSeparator(';')
	default:
		return formatForSeparator(',')
	}
}

func queryValue(r *http.Request, key string) string {
	if values := r.URL.Query(); len(values[key]) > 0 {
		return values[key][0]
	}
	for _, part := range strings.Split(r.URL.RawQuery, "&") {
		name, value, ok := strings.Cut(part, "=")
		if !ok || name != key {
			continue
		}
		decoded, err := url.QueryUnescape(value)
		if err == nil {
			return decoded
		}
	}
	return ""
}

func formatForSeparator(separator rune) (exportFormat, error) {
	switch separator {
	case '\r', '\n', '"', 0, utf8.RuneError:
		return exportFormat{}, fmt.Errorf("el separador indicado no es válido")
	}

	switch separator {
	case ',':
		return exportFormat{comma: ',', extension: "csv", contentType: "text/csv; charset=utf-8"}, nil
	case ';':
		return exportFormat{comma: ';', extension: "csv", contentType: "text/csv; charset=utf-8"}, nil
	case '\t':
		return exportFormat{comma: '\t', extension: "tsv", contentType: "text/tab-separated-values; charset=utf-8"}, nil
	case '|':
		return exportFormat{comma: '|', extension: "psv", contentType: "text/plain; charset=utf-8"}, nil
	default:
		return exportFormat{comma: separator, extension: "txt", contentType: "text/plain; charset=utf-8"}, nil
	}
}

func numericValue(value any) (float64, bool) {
	switch v := value.(type) {
	case float64:
		return v, true
	case float32:
		return float64(v), true
	case int:
		return float64(v), true
	case int64:
		return float64(v), true
	case uint64:
		return float64(v), true
	default:
		return 0, false
	}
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
