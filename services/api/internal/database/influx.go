package database

import (
	"context"
	"errors"
	"fmt"
	"time"

	influxdb2 "github.com/influxdata/influxdb-client-go/v2"
	"github.com/influxdata/influxdb-client-go/v2/api"

	"github.com/nijoko/Coloide-telemetry/internal/config"
)

const queryTemplate = `
from(bucket: params.bucket)
	|> range(start: time(v: params.inicio), stop: time(v: params.fin))
	|> filter(fn: (r) => r["_measurement"] == "kinco2")
	|> filter(fn: (r) => r["topic"] == params.topic)
	|> pivot(rowKey: ["_time"], columnKey: ["_field"], valueColumn: "_value")
	|> keep(columns: ["_time", "PH", "ORP", "TEMP", "PPM", "VOL"])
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

func (db *InfluxDB) GetData(ctx context.Context, topic string, inicio, fin time.Time) (*api.QueryTableResult, error) {
	params := map[string]interface{}{
		"bucket": db.bucket,
		"inicio": inicio.UTC().Format(time.RFC3339Nano),
		"fin":    fin.UTC().Format(time.RFC3339Nano),
		"topic":  topic,
	}

	result, err := db.queryAPI.QueryWithParams(ctx, queryTemplate, params)
	if err != nil {
		return nil, fmt.Errorf("query influxdb: %w", err)
	}

	return result, nil
}
