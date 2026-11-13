package report

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/go-pdf/fpdf"
)

const (
	pageWidth    = 210.0
	pageHeight   = 297.0
	margin       = 18.0
	contentWidth = pageWidth - 2*margin
)

var (
	colorBlue   = [3]int{44, 95, 138}
	colorGreen  = [3]int{26, 122, 62}
	colorRed    = [3]int{180, 45, 45}
	colorDark   = [3]int{33, 37, 41}
	colorGray   = [3]int{100, 110, 120}
	colorGrid   = [3]int{210, 216, 222}
	colorBg     = [3]int{238, 243, 247}
	colorSoft   = [3]int{248, 250, 252}
	colorOKBg   = [3]int{232, 245, 236}
	colorFailBg = [3]int{252, 235, 235}
)

type Sample struct {
	Time   time.Time
	Values map[string]float64
}

type Point struct {
	X float64
	Y float64
}

type Chart struct {
	Title  string
	YLabel string
	YMin   float64
	YMax   float64
	Lower  float64
	Upper  float64
	YTicks int
	XMax   float64
	XTicks int
	XLabel string
	Color  [3]int
	Points []Point
}

type Metric struct {
	Label       string
	Unit        string
	Min         float64
	Max         float64
	Avg         float64
	ExpectedMin float64
	ExpectedMax float64
	OK          bool
}

type Stage struct {
	Title     string
	Equipment string
	Metrics   []Metric
}

type Data struct {
	Lot                string
	Species            string
	Variety            string
	Product            string
	Client             string
	Destination        string
	Producer           string
	GGN                string
	Harvest            string
	Guide              string
	Emission           time.Time
	ProcessedKg        int
	DurationMin        int
	VariablesMonitored int
	Stages             []Stage
	Charts             []Chart

	StatusOK      bool
	StatusLabel   string
	StatusMessage string

	VerificationCode string

	Declaration string
}

func DefaultData() Data {
	return Data{
		Lot:                "REQ-2026-09-04-LC1-001",
		Species:            "Cereza",
		Variety:            "Lapins",
		Product:            "Cereza Lapins",
		Client:             "GESEX",
		Destination:        "Países Bajos (UE)",
		Producer:           "Agrícola Los Andes",
		GGN:                "4049123456789",
		Harvest:            "03-09-2026",
		Guide:              "45892",
		Emission:           time.Date(2026, 9, 5, 11, 45, 0, 0, time.UTC),
		ProcessedKg:        12450,
		DurationMin:        45,
		VariablesMonitored: 5,
		StatusOK:           true,
		StatusLabel:        "LOTE CONFORME",
		StatusMessage:      "Todas las variables del proceso se mantuvieron dentro del rango esperado durante el tratamiento.",
		Stages: []Stage{
			{
				Title:     "3.1 Volcador - Poly Sani pH-ORP",
				Equipment: "REQ-LC1-VLD-PSO",
				Metrics: []Metric{
					{Label: "pH", Min: 6.85, Max: 7.15, Avg: 7.01, ExpectedMin: 6.5, ExpectedMax: 7.5, OK: true},
					{Label: "ORP", Unit: "mV", Min: 650, Max: 705, Avg: 678.5, ExpectedMin: 600, ExpectedMax: 750, OK: true},
					{Label: "Temperatura", Unit: "°C", Min: 2.8, Max: 4.5, Avg: 3.6, ExpectedMin: 1, ExpectedMax: 5, OK: true},
				},
			},
			{
				Title:     "3.2 Corta Pedicelo - Poly Sani pH-ORP",
				Equipment: "REQ-LC1-CPT-PSO",
				Metrics: []Metric{
					{Label: "pH", Min: 6.8, Max: 7.2, Avg: 7.03, ExpectedMin: 6.5, ExpectedMax: 7.5, OK: true},
					{Label: "ORP", Unit: "mV", Min: 640, Max: 712, Avg: 680.2, ExpectedMin: 600, ExpectedMax: 750, OK: true},
					{Label: "Temperatura", Unit: "°C", Min: 2.5, Max: 4.8, Avg: 3.7, ExpectedMin: 1, ExpectedMax: 5, OK: true},
				},
			},
			{
				Title:     "3.3 Pozo Fungicida - Poly Fungi MIX",
				Equipment: "REQ-LC1-POZ-PFM",
				Metrics: []Metric{
					{Label: "pH", Min: 6.9, Max: 7.1, Avg: 7, ExpectedMin: 6.5, ExpectedMax: 7.5, OK: true},
					{Label: "Fungicida", Unit: "ppm", Min: 290, Max: 308, Avg: 299.5, ExpectedMin: 280, ExpectedMax: 320, OK: true},
					{Label: "Temperatura", Unit: "°C", Min: 3, Max: 4.7, Avg: 3.8, ExpectedMin: 1, ExpectedMax: 5, OK: true},
				},
			},
		},
		Charts: []Chart{
			{
				Title:  "Evolución del pH",
				YLabel: "pH",
				YMin:   6.0,
				YMax:   8.0,
				Lower:  6.5,
				Upper:  7.5,
				YTicks: 4,
				XMax:   10,
				XTicks: 5,
				XLabel: "Tiempo (h)",
				Color:  colorBlue,
				Points: []Point{
					{X: 0, Y: 6.85}, {X: 1, Y: 6.95}, {X: 2, Y: 7.10}, {X: 3, Y: 7.15},
					{X: 4, Y: 7.05}, {X: 5, Y: 6.90}, {X: 6, Y: 7.00}, {X: 7, Y: 7.10},
					{X: 8, Y: 7.05}, {X: 9, Y: 6.95}, {X: 10, Y: 7.01},
				},
			},
			{
				Title:  "Evolución del ORP",
				YLabel: "ORP (mV)",
				YMin:   550,
				YMax:   800,
				Lower:  600,
				Upper:  750,
				YTicks: 5,
				XMax:   10,
				XTicks: 5,
				XLabel: "Tiempo (h)",
				Color:  [3]int{224, 122, 32},
				Points: []Point{
					{X: 0, Y: 650}, {X: 1, Y: 665}, {X: 2, Y: 680}, {X: 3, Y: 705},
					{X: 4, Y: 690}, {X: 5, Y: 655}, {X: 6, Y: 670}, {X: 7, Y: 695},
					{X: 8, Y: 680}, {X: 9, Y: 650}, {X: 10, Y: 678},
				},
			},
			{
				Title:  "Evolución de la Temperatura",
				YLabel: "Temperatura (°C)",
				YMin:   0,
				YMax:   6,
				Lower:  1,
				Upper:  5,
				YTicks: 6,
				XMax:   10,
				XTicks: 5,
				XLabel: "Tiempo (h)",
				Color:  [3]int{192, 57, 43},
				Points: []Point{
					{X: 0, Y: 2.8}, {X: 1, Y: 3.1}, {X: 2, Y: 3.5}, {X: 3, Y: 4.5},
					{X: 4, Y: 4.1}, {X: 5, Y: 3.2}, {X: 6, Y: 3.0}, {X: 7, Y: 4.0},
					{X: 8, Y: 3.8}, {X: 9, Y: 2.9}, {X: 10, Y: 3.6},
				},
			},
		},
		VerificationCode: "A7K-9F2-B4X",
		Declaration:      "El presente reporte certifica que el lote fue procesado conforme a los parámetros establecidos en el sistema Coloide. Los datos presentados fueron capturados automáticamente por los equipos Poly Sani pH-ORP y Poly Fungi MIX, y almacenados sin alteraciones en la base de datos del sistema. Todas las variables del proceso se mantuvieron dentro del rango esperado.",
	}
}

type fieldSpec struct {
	Code        string
	Label       string
	Unit        string
	ExpectedMin float64
	ExpectedMax float64
	Chart       bool
	Color       [3]int
}

var fieldSpecs = []fieldSpec{
	{Code: "PH", Label: "pH", ExpectedMin: 6.5, ExpectedMax: 7.5, Chart: true, Color: colorBlue},
	{Code: "ORP", Label: "ORP", Unit: "mV", ExpectedMin: 600, ExpectedMax: 750, Chart: true, Color: [3]int{224, 122, 32}},
	{Code: "TEMP", Label: "Temperatura", Unit: "°C", ExpectedMin: 1, ExpectedMax: 5, Chart: true, Color: [3]int{192, 57, 43}},
	{Code: "CL", Label: "Cloro libre", Unit: "ppm", ExpectedMin: 0, ExpectedMax: 300, Color: [3]int{22, 130, 93}},
	{Code: "VOL", Label: "Volumen", Unit: "%", ExpectedMin: 0, ExpectedMax: 100, Color: [3]int{90, 100, 110}},
}

func BuildFromSamples(base Data, equipmentID string, samples []Sample) Data {
	filtered := make([]Sample, 0, len(samples))
	for _, sample := range samples {
		if len(sample.Values) > 0 {
			filtered = append(filtered, sample)
		}
	}
	if len(filtered) == 0 {
		return base
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].Time.Before(filtered[j].Time)
	})

	first := filtered[0].Time
	last := filtered[len(filtered)-1].Time
	duration := last.Sub(first).Minutes()
	if duration < 1 {
		duration = 1
	}

	xMax := math.Ceil(duration/5) * 5
	if xMax < 5 {
		xMax = 5
	}
	xTicks := 5
	if xMax > 120 {
		xTicks = 6
	}

	metrics := make([]Metric, 0, len(fieldSpecs))
	charts := make([]Chart, 0, len(fieldSpecs))

	for _, spec := range fieldSpecs {
		values := make([]float64, 0, len(filtered))
		points := make([]Point, 0, len(filtered))
		for _, sample := range filtered {
			value, ok := sample.Values[spec.Code]
			if !ok {
				continue
			}
			values = append(values, value)
			points = append(points, Point{X: sample.Time.Sub(first).Minutes(), Y: value})
		}
		if len(values) == 0 {
			continue
		}

		minValue := values[0]
		maxValue := values[0]
		sum := 0.0
		for _, value := range values {
			if value < minValue {
				minValue = value
			}
			if value > maxValue {
				maxValue = value
			}
			sum += value
		}

		ok := minValue >= spec.ExpectedMin && maxValue <= spec.ExpectedMax
		metrics = append(metrics, Metric{
			Label:       spec.Label,
			Unit:        spec.Unit,
			Min:         minValue,
			Max:         maxValue,
			Avg:         sum / float64(len(values)),
			ExpectedMin: spec.ExpectedMin,
			ExpectedMax: spec.ExpectedMax,
			OK:          ok,
		})

		if spec.Chart {
			yMin, yMax, yTicks := chartBounds(values, spec.ExpectedMin, spec.ExpectedMax, spec.Code)
			charts = append(charts, Chart{
				Title:  "Evolución de " + spec.Label,
				YLabel: spec.Label,
				YMin:   yMin,
				YMax:   yMax,
				Lower:  spec.ExpectedMin,
				Upper:  spec.ExpectedMax,
				YTicks: yTicks,
				XMax:   xMax,
				XTicks: xTicks,
				XLabel: "Tiempo (min)",
				Color:  spec.Color,
				Points: points,
			})
		}
	}

	allOK := len(metrics) > 0
	for _, metric := range metrics {
		if !metric.OK {
			allOK = false
			break
		}
	}

	base.DurationMin = int(math.Round(duration))
	base.VariablesMonitored = len(metrics)
	base.Stages = []Stage{{
		Title:     "3.1 Equipo " + equipmentID,
		Equipment: equipmentID,
		Metrics:   metrics,
	}}
	base.Charts = charts
	base.StatusOK = allOK
	if allOK {
		base.StatusLabel = "LOTE CONFORME"
		base.StatusMessage = "Todas las variables del proceso se mantuvieron dentro del rango esperado durante el tratamiento."
		base.Declaration = fmt.Sprintf("El presente reporte documenta el lote %s. Los datos presentados fueron capturados automáticamente por el equipo %s y almacenados sin alteraciones en la base de datos del sistema. Todas las variables del proceso se mantuvieron dentro del rango esperado.", base.Lot, equipmentID)
	} else {
		base.StatusLabel = "LOTE NO CONFORME"
		base.StatusMessage = "Se detectaron variables fuera del rango esperado. El lote requiere revisión antes de su liberación."
		base.Declaration = fmt.Sprintf("El presente reporte documenta el lote %s. Los datos presentados fueron capturados automáticamente por el equipo %s y almacenados sin alteraciones en la base de datos del sistema. Se detectaron variables fuera del rango esperado, por lo que el lote requiere revisión antes de su liberación.", base.Lot, equipmentID)
	}

	return base
}

func VerificationCode(lot, equipmentID string, samples []Sample) string {
	hash := sha256.New()
	fmt.Fprintf(hash, "%s|%s|%d", lot, equipmentID, len(samples))
	for _, sample := range samples {
		fmt.Fprintf(hash, "|%d", sample.Time.UTC().UnixNano())
		for _, field := range []string{"PH", "ORP", "TEMP", "CL", "VOL"} {
			if value, ok := sample.Values[field]; ok {
				fmt.Fprintf(hash, ":%g", value)
			}
		}
	}
	code := strings.ToUpper(hex.EncodeToString(hash.Sum(nil)[:6]))
	return code[0:4] + "-" + code[4:8] + "-" + code[8:12]
}

func chartBounds(values []float64, lower, upper float64, code string) (float64, float64, int) {
	minValue := values[0]
	maxValue := values[0]
	for _, value := range values {
		if value < minValue {
			minValue = value
		}
		if value > maxValue {
			maxValue = value
		}
	}

	yMin := math.Min(minValue, lower)
	yMax := math.Max(maxValue, upper)
	if yMax == yMin {
		yMax = yMin + 1
	}

	padding := (yMax - yMin) * 0.1
	yMin -= padding
	yMax += padding
	if code == "TEMP" || code == "CL" || code == "VOL" {
		if yMin < 0 {
			yMin = 0
		}
	}

	step := niceStep((yMax - yMin) / 5)
	if step <= 0 {
		step = 1
	}
	yMin = math.Floor(yMin/step) * step
	yMax = math.Ceil(yMax/step) * step
	ticks := int(math.Round((yMax - yMin) / step))
	if ticks < 3 || ticks > 8 {
		ticks = 5
	}

	return yMin, yMax, ticks
}

func niceStep(value float64) float64 {
	if value <= 0 {
		return 1
	}
	exponent := math.Floor(math.Log10(value))
	base := math.Pow(10, exponent)
	fraction := value / base
	switch {
	case fraction <= 1:
		return base
	case fraction <= 2:
		return 2 * base
	case fraction <= 5:
		return 5 * base
	default:
		return 10 * base
	}
}

type renderer struct {
	pdf *fpdf.Fpdf
	tr  func(string) string
}

func RenderPDF(w io.Writer, data Data) error {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(margin, 12, margin)
	pdf.SetAutoPageBreak(true, 18)
	pdf.AliasNbPages("{nb}")
	pdf.SetTitle("Reporte de Trazabilidad y Calidad", true)
	pdf.SetAuthor("Sistema Coloide - PolyNatural", true)
	pdf.SetCreator("Sistema Coloide - PolyNatural", true)

	r := &renderer{pdf: pdf, tr: pdf.UnicodeTranslatorFromDescriptor("")}
	pdf.SetFooterFunc(func() {
		pdf.SetY(-14)
		pdf.SetDrawColor(colorGrid[0], colorGrid[1], colorGrid[2])
		pdf.SetLineWidth(0.2)
		pdf.Line(margin, pdf.GetY(), pageWidth-margin, pdf.GetY())
		pdf.SetY(-10)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(colorGray[0], colorGray[1], colorGray[2])
		pdf.CellFormat(0, 5, r.tr(fmt.Sprintf("Sistema Coloide - PolyNatural  |  Página %d de {nb}", pdf.PageNo())), "", 0, "C", false, 0, "")
	})

	pdf.AddPage()
	r.cover(data)
	r.identification(data)
	r.stageTables(data)
	r.chartsSection(data)
	r.verification(data)
	r.declaration(data)

	if err := pdf.Error(); err != nil {
		return err
	}
	return pdf.Output(w)
}

func (r *renderer) cover(d Data) {
	r.pdf.SetFillColor(colorBlue[0], colorBlue[1], colorBlue[2])
	r.pdf.Rect(0, 0, pageWidth, 4, "F")
	r.pdf.Ln(7)

	r.pdf.SetFont("Helvetica", "B", 19)
	r.setText(colorBlue)
	r.cell(contentWidth, 9, "REPORTE DE TRAZABILIDAD", "", 1, "C")
	r.cell(contentWidth, 9, "Y CALIDAD", "", 1, "C")

	r.pdf.SetFont("Helvetica", "", 11)
	r.setText(colorGray)
	r.cell(contentWidth, 6, "Sistema Coloide · PolyNatural", "", 1, "C")
	r.pdf.Ln(3)

	r.pdf.SetFont("Helvetica", "", 9)
	r.pdf.SetDrawColor(colorGrid[0], colorGrid[1], colorGrid[2])
	r.pdf.SetFillColor(colorBg[0], colorBg[1], colorBg[2])
	r.pdf.SetLineWidth(0.2)
	labelW := 20.0
	valueW := contentWidth/2 - labelW
	r.cell(labelW, 7, "Lote:", "LTR", 0, "L")
	r.pdf.SetFont("Helvetica", "B", 8)
	r.cell(valueW, 7, d.Lot, "TR", 0, "L")
	r.pdf.SetFont("Helvetica", "", 9)
	r.cell(labelW, 7, "Emisión:", "LTR", 0, "L")
	r.pdf.SetFont("Helvetica", "B", 8)
	r.cell(valueW, 7, d.Emission.Format("02-01-2006 15:04"), "TR", 1, "L")
	r.pdf.SetFont("Helvetica", "", 9)
	r.cell(labelW, 7, "Planta:", "LBR", 0, "L")
	r.pdf.SetFont("Helvetica", "B", 8)
	r.cell(valueW, 7, "Requinoa", "BR", 0, "L")
	r.pdf.SetFont("Helvetica", "", 9)
	r.cell(labelW, 7, "Página:", "LBR", 0, "L")
	r.pdf.SetFont("Helvetica", "B", 8)
	r.cell(valueW, 7, fmt.Sprintf("%d de {nb}", r.pdf.PageNo()), "BR", 1, "L")
	r.pdf.Ln(5)

	statusColor := colorGreen
	statusBg := colorOKBg
	statusMark := "OK"
	if !d.StatusOK {
		statusColor = colorRed
		statusBg = colorFailBg
		statusMark = "ALERTA"
	}

	r.pdf.SetFillColor(statusBg[0], statusBg[1], statusBg[2])
	r.pdf.SetDrawColor(statusColor[0], statusColor[1], statusColor[2])
	r.pdf.SetLineWidth(0.7)
	y := r.pdf.GetY()
	r.pdf.Rect(margin, y, contentWidth, 21, "DF")
	r.pdf.SetFont("Helvetica", "B", 17)
	r.setText(statusColor)
	r.pdf.SetXY(margin+6, y+6)
	r.cell(22, 8, statusMark, "", 0, "L")
	r.pdf.SetFont("Helvetica", "B", 12)
	r.pdf.SetXY(margin+32, y+3)
	r.cell(contentWidth-38, 6, d.StatusLabel, "", 1, "L")
	r.pdf.SetFont("Helvetica", "", 9)
	r.setText(colorDark)
	r.pdf.SetX(margin + 32)
	r.pdf.MultiCell(contentWidth-38, 4, r.tr(d.StatusMessage), "", "L", false)
	r.pdf.SetY(y + 25)

	r.section("1. Resumen Ejecutivo", false)
	r.summaryBoxes(d)
	r.pdf.Ln(2)
}

func (r *renderer) summaryBoxes(d Data) {
	processed := "—"
	if d.ProcessedKg > 0 {
		processed = fmt.Sprintf("%s kg", formatInt(d.ProcessedKg))
	}
	stageLabel := fmt.Sprintf("%d Etapas", len(d.Stages))
	if len(d.Stages) == 1 {
		stageLabel = "1 Etapa"
	}
	items := []struct {
		value string
		label string
	}{
		{processed, "Procesados"},
		{fmt.Sprintf("%d min", d.DurationMin), "Duración"},
		{stageLabel, "del Proceso"},
		{fmt.Sprintf("%d Variables", d.VariablesMonitored), "Monitoreadas"},
	}

	boxW := contentWidth / 4
	y := r.pdf.GetY()
	for i, item := range items {
		x := margin + float64(i)*boxW
		r.pdf.SetFillColor(colorBg[0], colorBg[1], colorBg[2])
		r.pdf.SetDrawColor(colorGrid[0], colorGrid[1], colorGrid[2])
		r.pdf.Rect(x, y, boxW-2, 18, "DF")
		r.pdf.SetFont("Helvetica", "B", 12)
		r.setText(colorBlue)
		r.pdf.SetXY(x, y+3)
		r.cell(boxW-2, 6, item.value, "", 0, "C")
		r.pdf.SetFont("Helvetica", "", 8)
		r.setText(colorGray)
		r.pdf.SetXY(x, y+10)
		r.cell(boxW-2, 5, item.label, "", 0, "C")
	}
	r.pdf.SetY(y + 22)
}

func (r *renderer) identification(d Data) {
	r.section("2. Identificación y Origen", true)

	colW := (contentWidth - 4) / 2
	y := r.pdf.GetY()
	r.infoTable(margin, y, colW, "Datos del Producto", [][2]string{
		{"Especie", d.Species},
		{"Variedad", d.Variety},
		{"Cliente", d.Client},
		{"Destino", d.Destination},
	})
	r.infoTable(margin+colW+4, y, colW, "Datos de Origen", [][2]string{
		{"Productor", d.Producer},
		{"GGN", d.GGN},
		{"Cosecha", d.Harvest},
		{"Guía despacho", d.Guide},
	})
	r.pdf.SetY(y + 36)
}

func (r *renderer) infoTable(x, y, w float64, title string, rows [][2]string) {
	r.pdf.SetFont("Helvetica", "B", 10)
	r.setText(colorBlue)
	r.pdf.SetXY(x, y)
	r.cell(w, 6, title, "", 1, "L")
	r.pdf.SetDrawColor(colorGrid[0], colorGrid[1], colorGrid[2])
	r.pdf.Line(x, r.pdf.GetY(), x+w, r.pdf.GetY())

	labelW := 30.0
	for _, row := range rows {
		r.pdf.SetFont("Helvetica", "", 8)
		r.setText(colorGray)
		r.pdf.SetXY(x, r.pdf.GetY()+1)
		r.cell(labelW, 5.5, row[0], "B", 0, "L")
		r.pdf.SetFont("Helvetica", "B", 8)
		r.setText(colorDark)
		r.cell(w-labelW, 5.5, row[1], "B", 1, "L")
	}
}

func (r *renderer) stageTables(d Data) {
	r.section("3. Parámetros por Etapa del Proceso", true)
	for _, stage := range d.Stages {
		r.ensure(38)
		r.pdf.SetFont("Helvetica", "B", 10)
		r.setText(colorBlue)
		r.cell(contentWidth, 6, stage.Title, "", 1, "L")
		r.pdf.SetFont("Helvetica", "", 8)
		r.setText(colorGray)
		r.cell(contentWidth, 4.5, "Equipo: "+stage.Equipment, "", 1, "L")
		r.pdf.Ln(1)

		headers := []string{"Variable", "Mínimo", "Máximo", "Promedio", "Rango Esperado", "Estado"}
		widths := []float64{42, 22, 22, 25, 39, 24}
		r.tableHeader(headers, widths)
		for _, metric := range stage.Metrics {
			r.pdf.SetFont("Helvetica", "", 8)
			r.setText(colorDark)
			label := metric.Label
			if metric.Unit != "" {
				label += " (" + metric.Unit + ")"
			}
			r.cell(widths[0], 6, label, "B", 0, "L")
			r.cell(widths[1], 6, formatFloat(metric.Min), "B", 0, "R")
			r.cell(widths[2], 6, formatFloat(metric.Max), "B", 0, "R")
			r.cell(widths[3], 6, formatFloat(metric.Avg), "B", 0, "R")
			r.cell(widths[4], 6, formatRange(metric.ExpectedMin, metric.ExpectedMax), "B", 0, "C")
			if metric.OK {
				r.setText(colorGreen)
				r.pdf.SetFont("Helvetica", "B", 8)
				r.cell(widths[5], 6, "Cumple", "B", 1, "C")
			} else {
				r.setText(colorRed)
				r.pdf.SetFont("Helvetica", "B", 8)
				r.cell(widths[5], 6, "No cumple", "B", 1, "C")
			}
		}
		r.pdf.Ln(4)
	}
}

func (r *renderer) chartsSection(d Data) {
	r.ensure(125)
	r.section("4. Evolución Temporal de las Variables", true)
	r.pdf.SetFont("Helvetica", "", 9)
	r.setText(colorDark)
	r.pdf.MultiCell(contentWidth, 4.5, r.tr("A continuación se presenta la evolución de cada variable crítica durante el proceso. Las líneas punteadas verdes indican los límites inferior y superior del rango esperado."), "", "L", false)
	r.pdf.Ln(4)

	for _, chart := range d.Charts {
		r.ensure(80)
		r.chart(chart)
		r.pdf.Ln(4)
	}
}

func (r *renderer) chart(c Chart) {
	x0 := margin
	y0 := r.pdf.GetY()
	titleH := 7.0
	plotX := x0 + 18
	plotY := y0 + titleH + 3
	plotW := contentWidth - 22
	plotH := 50.0

	r.pdf.SetFont("Helvetica", "B", 10)
	r.setText(colorDark)
	r.pdf.SetXY(x0, y0)
	r.cell(contentWidth, titleH, c.Title, "", 0, "L")

	r.pdf.SetFillColor(colorSoft[0], colorSoft[1], colorSoft[2])
	r.pdf.Rect(plotX, plotY, plotW, plotH, "F")

	r.pdf.SetLineWidth(0.2)
	yTicks := c.YTicks
	if yTicks <= 0 {
		yTicks = 4
	}
	for i := 0; i <= yTicks; i++ {
		y := plotY + plotH*float64(i)/float64(yTicks)
		r.pdf.SetDrawColor(colorGrid[0], colorGrid[1], colorGrid[2])
		r.pdf.Line(plotX, y, plotX+plotW, y)
		value := c.YMax - (c.YMax-c.YMin)*float64(i)/float64(yTicks)
		r.pdf.SetFont("Helvetica", "", 7)
		r.setText(colorGray)
		r.pdf.SetXY(plotX-17, y-2)
		r.cell(15, 4, formatAxis(value, c.YMax-c.YMin), "", 0, "R")
	}

	xTicks := c.XTicks
	if xTicks <= 0 {
		xTicks = 5
	}
	xMax := c.XMax
	if xMax <= 0 {
		xMax = 10
	}
	for i := 0; i <= xTicks; i++ {
		x := plotX + plotW*float64(i)/float64(xTicks)
		r.pdf.SetDrawColor(colorGrid[0], colorGrid[1], colorGrid[2])
		r.pdf.Line(x, plotY, x, plotY+plotH)
		r.pdf.SetFont("Helvetica", "", 7)
		r.setText(colorGray)
		r.pdf.SetXY(x-8, plotY+plotH+1)
		value := xMax * float64(i) / float64(xTicks)
		r.cell(16, 4, formatXAxis(value, xMax), "", 0, "C")
	}

	r.pdf.SetDrawColor(colorDark[0], colorDark[1], colorDark[2])
	r.pdf.SetLineWidth(0.35)
	r.pdf.Line(plotX, plotY, plotX, plotY+plotH)
	r.pdf.Line(plotX, plotY+plotH, plotX+plotW, plotY+plotH)

	r.pdf.SetDrawColor(colorGreen[0], colorGreen[1], colorGreen[2])
	r.pdf.SetLineWidth(0.5)
	r.pdf.SetDashPattern([]float64{1.8, 1.4}, 0)
	r.pdf.Line(plotX, r.chartY(c, c.Upper, plotY, plotH), plotX+plotW, r.chartY(c, c.Upper, plotY, plotH))
	r.pdf.Line(plotX, r.chartY(c, c.Lower, plotY, plotH), plotX+plotW, r.chartY(c, c.Lower, plotY, plotH))
	r.pdf.SetDashPattern([]float64{}, 0)

	r.pdf.SetDrawColor(c.Color[0], c.Color[1], c.Color[2])
	r.pdf.SetLineWidth(0.9)
	for i := 1; i < len(c.Points); i++ {
		p0 := c.Points[i-1]
		p1 := c.Points[i]
		r.pdf.Line(
			r.chartX(c, p0.X, plotX, plotW),
			r.chartY(c, p0.Y, plotY, plotH),
			r.chartX(c, p1.X, plotX, plotW),
			r.chartY(c, p1.Y, plotY, plotH),
		)
	}

	r.pdf.SetFillColor(c.Color[0], c.Color[1], c.Color[2])
	for _, point := range c.Points {
		r.pdf.Circle(r.chartX(c, point.X, plotX, plotW), r.chartY(c, point.Y, plotY, plotH), 0.85, "F")
	}

	r.pdf.SetFont("Helvetica", "", 7)
	r.setText(colorGray)
	r.pdf.SetXY(plotX+plotW/2-15, plotY+plotH+4)
	xLabel := c.XLabel
	if xLabel == "" {
		xLabel = "Tiempo (h)"
	}
	r.cell(30, 4, xLabel, "", 0, "C")

	legendY := plotY + plotH + 9
	r.pdf.SetDrawColor(c.Color[0], c.Color[1], c.Color[2])
	r.pdf.SetLineWidth(0.9)
	r.pdf.Line(plotX, legendY+2, plotX+10, legendY+2)
	r.pdf.SetFillColor(c.Color[0], c.Color[1], c.Color[2])
	r.pdf.Circle(plotX, legendY+2, 0.8, "F")
	r.pdf.SetFont("Helvetica", "", 7)
	r.setText(colorGray)
	r.pdf.SetXY(plotX+12, legendY)
	r.cell(28, 4, "Datos", "", 0, "L")

	r.pdf.SetDrawColor(colorGreen[0], colorGreen[1], colorGreen[2])
	r.pdf.SetLineWidth(0.5)
	r.pdf.SetDashPattern([]float64{1.8, 1.4}, 0)
	r.pdf.Line(plotX+42, legendY+2, plotX+52, legendY+2)
	r.pdf.SetDashPattern([]float64{}, 0)
	r.pdf.SetXY(plotX+54, legendY)
	r.cell(42, 4, "Límites esperados", "", 0, "L")

	r.pdf.SetY(legendY + 7)
}

func (r *renderer) verification(d Data) {
	r.section("5. Verificación y Trazabilidad", true)
	r.pdf.SetFont("Helvetica", "", 9)
	r.setText(colorDark)
	r.pdf.MultiCell(contentWidth, 4.5, r.tr("Este reporte cuenta con un código único de trazabilidad. Consérvelo para consultas o validación interna del documento."), "", "L", false)
	r.pdf.Ln(4)

	r.ensure(34)
	y := r.pdf.GetY()
	boxH := 24.0
	r.pdf.SetFillColor(colorBg[0], colorBg[1], colorBg[2])
	r.pdf.SetDrawColor(colorGrid[0], colorGrid[1], colorGrid[2])
	r.pdf.Rect(margin, y, contentWidth, boxH, "DF")

	r.pdf.SetFont("Helvetica", "B", 9)
	r.setText(colorGray)
	r.pdf.SetXY(margin+6, y+5)
	r.cell(60, 5, "Código de trazabilidad:", "", 0, "L")
	r.pdf.SetFont("Helvetica", "B", 15)
	r.setText(colorBlue)
	r.pdf.SetXY(margin+6, y+11)
	r.cell(100, 8, d.VerificationCode, "", 0, "L")

	r.pdf.SetFont("Helvetica", "", 8)
	r.setText(colorGray)
	r.pdf.SetXY(margin+6, y+19)
	r.cell(120, 4, "Documento generado automáticamente por el Sistema Coloide.", "", 0, "L")
	r.pdf.SetY(y + boxH + 5)
}

func (r *renderer) declaration(d Data) {
	r.section("6. Declaración de Conformidad", true)
	r.ensure(40)

	y := r.pdf.GetY()
	boxH := 30.0
	r.pdf.SetFillColor(colorBg[0], colorBg[1], colorBg[2])
	r.pdf.SetDrawColor(colorBlue[0], colorBlue[1], colorBlue[2])
	r.pdf.SetLineWidth(0.4)
	r.pdf.Rect(margin, y, contentWidth, boxH, "DF")
	r.pdf.SetFont("Helvetica", "", 8.5)
	r.setText(colorDark)
	r.pdf.SetXY(margin+5, y+4)
	r.pdf.MultiCell(contentWidth-10, 4.2, r.tr(d.Declaration), "", "L", false)
	r.pdf.SetY(y + boxH + 12)

	r.ensure(28)
	sigY := r.pdf.GetY() + 8
	sigW := 75.0
	r.pdf.SetDrawColor(colorDark[0], colorDark[1], colorDark[2])
	r.pdf.SetLineWidth(0.3)
	r.pdf.Line(margin+5, sigY, margin+5+sigW, sigY)
	r.pdf.Line(margin+contentWidth-sigW-5, sigY, margin+contentWidth-5, sigY)

	r.pdf.SetFont("Helvetica", "B", 9)
	r.setText(colorDark)
	r.pdf.SetXY(margin+5, sigY+2)
	r.cell(sigW, 5, "Juan Mamani", "", 0, "C")
	r.pdf.SetFont("Helvetica", "", 8)
	r.setText(colorGray)
	r.pdf.SetXY(margin+5, sigY+7)
	r.cell(sigW, 4, "Responsable Técnico", "", 0, "C")
	r.pdf.SetXY(margin+5, sigY+11)
	r.cell(sigW, 4, "Sistema Coloide", "", 0, "C")

	r.pdf.SetFont("Helvetica", "B", 9)
	r.setText(colorDark)
	r.pdf.SetXY(margin+contentWidth-sigW-5, sigY+2)
	r.cell(sigW, 5, "Jefe de Calidad", "", 0, "C")
	r.pdf.SetFont("Helvetica", "", 8)
	r.setText(colorGray)
	r.pdf.SetXY(margin+contentWidth-sigW-5, sigY+7)
	r.cell(sigW, 4, "PolyNatural", "", 0, "C")
	r.pdf.SetXY(margin+contentWidth-sigW-5, sigY+11)
	r.cell(sigW, 4, "(Pendiente de firma)", "", 0, "C")
}

func (r *renderer) section(title string, pageBreak bool) {
	if pageBreak {
		r.ensure(22)
	}
	r.pdf.Ln(2)
	r.pdf.SetFont("Helvetica", "B", 12)
	r.setText(colorBlue)
	r.pdf.CellFormat(contentWidth, 8, r.tr(title), "", 1, "L", false, 0, "")
	r.pdf.SetDrawColor(colorBlue[0], colorBlue[1], colorBlue[2])
	r.pdf.SetLineWidth(0.35)
	r.pdf.Line(margin, r.pdf.GetY(), pageWidth-margin, r.pdf.GetY())
	r.pdf.SetTextColor(colorDark[0], colorDark[1], colorDark[2])
	r.pdf.Ln(2)
}

func (r *renderer) tableHeader(headers []string, widths []float64) {
	r.pdf.SetFillColor(colorBg[0], colorBg[1], colorBg[2])
	r.pdf.SetDrawColor(colorGrid[0], colorGrid[1], colorGrid[2])
	r.pdf.SetFont("Helvetica", "B", 7.5)
	r.setText(colorBlue)
	for i, header := range headers {
		align := "C"
		if i == 0 {
			align = "L"
		}
		r.pdf.CellFormat(widths[i], 6, r.tr(header), "B", 0, align, true, 0, "")
	}
	r.pdf.Ln(6)
}

func (r *renderer) cell(w, h float64, text, border string, ln int, align string) {
	r.pdf.CellFormat(w, h, r.tr(text), border, ln, align, false, 0, "")
}

func (r *renderer) setText(color [3]int) {
	r.pdf.SetTextColor(color[0], color[1], color[2])
}

func (r *renderer) ensure(height float64) {
	if r.pdf.GetY()+height > pageHeight-18 {
		r.pdf.AddPage()
	}
}

func (r *renderer) chartX(c Chart, x, plotX, plotW float64) float64 {
	xMax := c.XMax
	if xMax <= 0 {
		xMax = 10
	}
	return plotX + (x/xMax)*plotW
}

func (r *renderer) chartY(c Chart, y, plotY, plotH float64) float64 {
	return plotY + ((c.YMax-y)/(c.YMax-c.YMin))*plotH
}

func formatFloat(value float64) string {
	return fmt.Sprintf("%.2f", value)
}

func formatRange(min, max float64) string {
	return fmt.Sprintf("%.2f - %.2f", min, max)
}

func formatAxis(value, span float64) string {
	if span >= 100 {
		return fmt.Sprintf("%.0f", value)
	}
	return fmt.Sprintf("%.1f", value)
}

func formatXAxis(value, span float64) string {
	if span >= 10 {
		return fmt.Sprintf("%.0f", value)
	}
	if span >= 1 {
		return fmt.Sprintf("%.1f", value)
	}
	return fmt.Sprintf("%.2f", value)
}

func formatInt(value int) string {
	text := fmt.Sprintf("%d", value)
	if len(text) <= 3 {
		return text
	}
	var parts []string
	for len(text) > 3 {
		parts = append([]string{text[len(text)-3:]}, parts...)
		text = text[:len(text)-3]
	}
	parts = append([]string{text}, parts...)
	return strings.Join(parts, ".")
}
