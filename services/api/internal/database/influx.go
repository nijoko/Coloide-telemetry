package database

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"

	"github.com/nijoko/Coloide-telemetry/internal/config"
)

const queryTemplate = `
from(bucket: %s)
	|> range(start: time(v: %s), stop: time(v: %s))
	|> filter(fn: (r) => r["_measurement"] == "kinco2")
	|> filter(fn: (r) => r["equipo_id"] == %s)
	|> pivot(rowKey: ["_time"], columnKey: ["_field"], valueColumn: "_value")
	|> sort(columns: ["_time"])
`

const queryTemplateByTopic = `
from(bucket: %s)
	|> range(start: time(v: %s), stop: time(v: %s))
	|> filter(fn: (r) => r["_measurement"] == "kinco2")
	|> filter(fn: (r) => r["topic"] == %s)
	|> pivot(rowKey: ["_time"], columnKey: ["_field"], valueColumn: "_value")
	|> sort(columns: ["_time"])
`

type InfluxDB struct {
	client   influxdb2.Client
	queryAPI api.QueryAPI
	bucket   string
}

func New(cfg *config.Config) (*InfluxDB, error) {
	client := influxdb2.NewClient(cfg.InfluxURL, cfg.InfluxToken)
	if client == nil {
		return nil, errors.New("invalid influxdb client configuration")
	}

	return &InfluxDB{
		client:   client,
		queryAPI: client.QueryAPI(cfg.InfluxOrg),
		bucket:   cfg.InfluxBucket,
	}, nil
}

func (db *InfluxDB) Close() {
	db.client.Close()
}

func (db *InfluxDB) GetData(ctx context.Context, equipoID string, inicio, fin time.Time) (*api.QueryTableResult, error) {
	return db.query(ctx, queryTemplate, equipoID, inicio, fin)
}

func (db *InfluxDB) GetDataByTopic(ctx context.Context, topic string, inicio, fin time.Time) (*api.QueryTableResult, error) {
	return db.query(ctx, queryTemplateByTopic, topic, inicio, fin)
}

func (db *InfluxDB) query(ctx context.Context, template, filter string, inicio, fin time.Time) (*api.QueryTableResult, error) {
	query := fmt.Sprintf(template,
		fluxString(db.bucket),
		fluxString(inicio.UTC().Format(time.RFC3339Nano)),
		fluxString(fin.UTC().Format(time.RFC3339Nano)),
		fluxString(filter),
	)

	result, err := db.queryAPI.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("query influxdb: %w", err)
	}

	return result, nil
}

func fluxString(value string) string {
	var b strings.Builder
	b.WriteByte('"')

	for i := 0; i < len(value); i++ {
		c := value[i]
		switch c {
		case '\\':
			b.WriteString(`\\`)
		case '"':
			b.WriteString(`\"`)
		case '\n':
			b.WriteString(`\n`)
		case '\r':
			b.WriteString(`\r`)
		case '\t':
			b.WriteString(`\t`)
		case '$':
			if i+1 < len(value) && value[i+1] == '{' {
				b.WriteString(`\$`)
			} else {
				b.WriteByte(c)
			}
		default:
			if c < 0x20 || c == 0x7f {
				fmt.Fprintf(&b, `\x%02x`, c)
			} else {
				b.WriteByte(c)
			}
		}
	}

	b.WriteByte('"')
	return b.String()
}
