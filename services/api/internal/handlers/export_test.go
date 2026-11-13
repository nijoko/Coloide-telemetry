package handlers

import (
	"net/http/httptest"
	"testing"
)

func TestDelimiterFor(t *testing.T) {
	tests := []struct {
		name      string
		query     string
		format    string
		wantComma rune
		wantExt   string
		wantError bool
	}{
		{name: "default csv", format: "csv", wantComma: ',', wantExt: "csv"},
		{name: "semicolon", query: "separador=%3B", format: "csv", wantComma: ';', wantExt: "csv"},
		{name: "raw semicolon", query: "separador=;", format: "csv", wantComma: ';', wantExt: "csv"},
		{name: "encoded tab", query: "separador=%09", format: "csv", wantComma: '\t', wantExt: "tsv"},
		{name: "semicolon name", query: "separador=punto_y_coma", format: "csv", wantComma: ';', wantExt: "csv"},
		{name: "tab name", query: "separador=tab", format: "csv", wantComma: '\t', wantExt: "tsv"},
		{name: "pipe name", query: "separador=pipe", format: "csv", wantComma: '|', wantExt: "psv"},
		{name: "tsv format", format: "tsv", wantComma: '\t', wantExt: "tsv"},
		{name: "excel format", format: "excel", wantComma: ';', wantExt: "csv"},
		{name: "custom pipe", query: "separador=%7C", format: "csv", wantComma: '|', wantExt: "psv"},
		{name: "multi char", query: "separador=%3B%3B", format: "csv", wantError: true},
		{name: "invalid newline", query: "separador=%0A", format: "csv", wantError: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/api/exportar?"+tt.query, nil)
			got, err := delimiterFor(req, tt.format)
			if tt.wantError {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.comma != tt.wantComma {
				t.Errorf("comma = %q, want %q", got.comma, tt.wantComma)
			}
			if got.extension != tt.wantExt {
				t.Errorf("extension = %q, want %q", got.extension, tt.wantExt)
			}
		})
	}
}

func TestExportRejectsUnknownFormat(t *testing.T) {
	handler := &Handler{}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/api/exportar?formato=xml", nil)

	handler.Export(recorder, request)

	if recorder.Code != 400 {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
}

func TestExportPDFWithoutDatabase(t *testing.T) {
	handler := &Handler{}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/api/reporte", nil)

	handler.ExportPDF(recorder, request)

	if recorder.Code != 503 {
		t.Fatalf("status = %d, want 503", recorder.Code)
	}
}

func TestExportPDFRejectsInvalidRange(t *testing.T) {
	handler := &Handler{}
	recorder := httptest.NewRecorder()
	request := httptest.NewRequest("GET", "/api/reporte?inicio=2026-11-12T22:00:00Z&fin=2026-11-12T21:00:00Z", nil)

	handler.ExportPDF(recorder, request)

	if recorder.Code != 400 {
		t.Fatalf("status = %d, want 400", recorder.Code)
	}
}
