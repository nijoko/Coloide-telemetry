package report

import (
	"bytes"
	"testing"
	"time"
)

func TestDefaultData(t *testing.T) {
	data := DefaultData()
	if data.Lot != "REQ-2026-09-04-LC1-001" {
		t.Fatalf("unexpected lot: %s", data.Lot)
	}
	if len(data.Stages) != 3 {
		t.Fatalf("expected 3 stages, got %d", len(data.Stages))
	}
	if len(data.Charts) != 3 {
		t.Fatalf("expected 3 charts, got %d", len(data.Charts))
	}
	if data.VerificationCode == "" {
		t.Fatal("verification code must be present")
	}
}

func TestRenderPDF(t *testing.T) {
	var buf bytes.Buffer
	if err := RenderPDF(&buf, DefaultData()); err != nil {
		t.Fatalf("render pdf: %v", err)
	}
	if !bytes.HasPrefix(buf.Bytes(), []byte("%PDF-")) {
		t.Fatalf("output is not a PDF: %q", buf.Bytes()[:8])
	}
	if buf.Len() < 5000 {
		t.Fatalf("pdf looks too small: %d bytes", buf.Len())
	}
}

func TestBuildFromSamples(t *testing.T) {
	start := time.Date(2026, 11, 12, 21, 0, 0, 0, time.UTC)
	samples := []Sample{
		{Time: start, Values: map[string]float64{"PH": 7.0, "ORP": 650, "TEMP": 3.2, "CL": 1.5, "VOL": 50}},
		{Time: start.Add(5 * time.Minute), Values: map[string]float64{"PH": 7.1, "ORP": 660, "TEMP": 3.4, "CL": 1.7, "VOL": 60}},
		{Time: start.Add(10 * time.Minute), Values: map[string]float64{"PH": 7.2, "ORP": 670, "TEMP": 3.6, "CL": 1.9, "VOL": 70}},
	}

	data := BuildFromSamples(DefaultData(), "REQ-COS-HID1-PSO", samples)
	if len(data.Stages) != 1 {
		t.Fatalf("stages = %d, want 1", len(data.Stages))
	}
	if len(data.Stages[0].Metrics) != 5 {
		t.Fatalf("metrics = %d, want 5", len(data.Stages[0].Metrics))
	}
	if len(data.Charts) != 3 {
		t.Fatalf("charts = %d, want 3", len(data.Charts))
	}
	if !data.StatusOK || data.StatusLabel != "LOTE CONFORME" {
		t.Fatalf("status = %v %q, want conforming", data.StatusOK, data.StatusLabel)
	}
	if data.DurationMin != 10 {
		t.Fatalf("duration = %d, want 10", data.DurationMin)
	}
	if data.Charts[0].XMax != 10 || data.Charts[0].XLabel != "Tiempo (min)" {
		t.Fatalf("unexpected chart x-axis: max=%v label=%q", data.Charts[0].XMax, data.Charts[0].XLabel)
	}
}

func TestBuildFromSamplesDetectsOutOfRange(t *testing.T) {
	start := time.Date(2026, 11, 12, 21, 0, 0, 0, time.UTC)
	samples := []Sample{
		{Time: start, Values: map[string]float64{"PH": 9.0, "ORP": 30, "TEMP": 14, "CL": 208, "VOL": 100}},
	}

	data := BuildFromSamples(DefaultData(), "REQ-COS-HID1-PSO", samples)
	if data.StatusOK {
		t.Fatal("expected non-conforming status")
	}
	if data.StatusLabel != "LOTE NO CONFORME" {
		t.Fatalf("status label = %q", data.StatusLabel)
	}
}

func TestVerificationCodeChangesWithData(t *testing.T) {
	start := time.Date(2026, 11, 12, 21, 0, 0, 0, time.UTC)
	first := []Sample{{Time: start, Values: map[string]float64{"PH": 7.0}}}
	second := []Sample{{Time: start, Values: map[string]float64{"PH": 7.1}}}

	codeA := VerificationCode("REQ-1", "EQ-1", first)
	codeB := VerificationCode("REQ-1", "EQ-1", second)
	if codeA == codeB {
		t.Fatalf("verification code should depend on data: %s", codeA)
	}
	if len(codeA) != 14 {
		t.Fatalf("unexpected code format: %q", codeA)
	}
}
