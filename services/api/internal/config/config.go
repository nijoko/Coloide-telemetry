package config

import (
	"errors"
	"os"
)

type Config struct {
	Port         string
	InfluxURL    string
	InfluxToken  string
	InfluxOrg    string
	InfluxBucket string
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:         getenv("PORT", "8080"),
		InfluxURL:    getenv("INFLUXDB_URL", "http://influxdb:8086"),
		InfluxToken:  os.Getenv("INFLUXDB_TOKEN"),
		InfluxOrg:    getenv("INFLUXDB_ORG", "coloi"),
		InfluxBucket: getenv("INFLUXDB_BUCKET", "polynatural"),
	}

	if cfg.InfluxToken == "" {
		return nil, errors.New("INFLUXDB_TOKEN is not defined")
	}

	return cfg, nil
}

func getenv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
