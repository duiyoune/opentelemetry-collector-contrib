// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package alibabacloudmysqlduckdbexporter // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter"

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/config/configopaque"
	"go.opentelemetry.io/collector/config/configoptional"
	"go.opentelemetry.io/collector/config/configretry"
	"go.opentelemetry.io/collector/config/configtls"
	"go.opentelemetry.io/collector/exporter/exporterhelper"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter/internal/metrics"
)

// Config defines configuration for MySQL/DuckDB exporter.
type Config struct {
	// collectorVersion is the build version of the collector. This is overridden when an exporter is initialized.
	collectorVersion string

	TimeoutSettings           exporterhelper.TimeoutConfig `mapstructure:",squash"`
	configretry.BackOffConfig `mapstructure:"retry_on_failure"`
	QueueSettings             configoptional.Optional[exporterhelper.QueueBatchConfig] `mapstructure:"sending_queue"`

	// DSN is the MySQL connection string (Data Source Name).
	// Format: user:password@tcp(host:port)/database?params
	DSN configopaque.String `mapstructure:"dsn"`
	// Database is the database name to export. If not specified, will use the database from DSN.
	Database string `mapstructure:"database"`
	// TLS is the TLS config for connecting to MySQL.
	TLS configtls.ClientConfig `mapstructure:"tls"`
	// LogsTableName is the table name for logs. default is `otel_logs`.
	LogsTableName string `mapstructure:"logs_table_name"`
	// TracesTableName is the table name for traces. default is `otel_traces`.
	TracesTableName string `mapstructure:"traces_table_name"`
	// MetricsTableName is the table name for metrics. default is `otel_metrics`.
	//
	// Deprecated: MetricsTableName exists for historical compatibility
	// and should not be used. To set the metrics tables name,
	// use the MetricsTables parameter instead.
	MetricsTableName string `mapstructure:"metrics_table_name"`
	// TTL is The data time-to-live example 30m, 48h. 0 means no ttl.
	// Note: MySQL doesn't support TTL natively, this is for DuckDB compatibility.
	TTL time.Duration `mapstructure:"ttl"`
	// CreateSchema if set to true will run the DDL for creating the database and tables. default is true.
	CreateSchema bool `mapstructure:"create_schema"`
	// MaxOpenConns sets the maximum number of open connections to the database.
	MaxOpenConns int `mapstructure:"max_open_conns"`
	// MaxIdleConns sets the maximum number of connections in the idle connection pool.
	MaxIdleConns int `mapstructure:"max_idle_conns"`
	// ConnMaxLifetime sets the maximum amount of time a connection may be reused.
	ConnMaxLifetime time.Duration `mapstructure:"conn_max_lifetime"`
	// MetricsTables defines the table names for metric types.
	MetricsTables MetricTablesConfig `mapstructure:"metrics_tables"`
}

type MetricTablesConfig struct {
	// Gauge is the table name for gauge metric type. default is `otel_metrics_gauge`.
	Gauge metrics.MetricTypeConfig `mapstructure:"gauge"`
	// Sum is the table name for sum metric type. default is `otel_metrics_sum`.
	Sum metrics.MetricTypeConfig `mapstructure:"sum"`
	// Summary is the table name for summary metric type. default is `otel_metrics_summary`.
	Summary metrics.MetricTypeConfig `mapstructure:"summary"`
	// Histogram is the table name for histogram metric type. default is `otel_metrics_histogram`.
	Histogram metrics.MetricTypeConfig `mapstructure:"histogram"`
	// ExponentialHistogram is the table name for exponential histogram metric type. default is `otel_metrics_exponential_histogram`.
	ExponentialHistogram metrics.MetricTypeConfig `mapstructure:"exponential_histogram"`
}

const (
	defaultDatabase           = "default"
	defaultMetricTableName    = "otel_metrics"
	defaultGaugeSuffix        = "_gauge"
	defaultSumSuffix          = "_sum"
	defaultSummarySuffix     = "_summary"
	defaultHistogramSuffix    = "_histogram"
	defaultExpHistogramSuffix = "_exponential_histogram"
	defaultMaxOpenConns       = 10
	defaultMaxIdleConns       = 5
	defaultConnMaxLifetime    = 5 * time.Minute
)

var (
	errConfigNoDSN = errors.New("dsn must be specified")
)

func createDefaultConfig() component.Config {
	return &Config{
		collectorVersion: "unknown",

		TimeoutSettings:  exporterhelper.NewDefaultTimeoutConfig(),
		QueueSettings:    configoptional.Some(exporterhelper.NewDefaultQueueConfig()),
		BackOffConfig:    configretry.NewDefaultBackOffConfig(),
		Database:         defaultDatabase,
		LogsTableName:    "otel_logs",
		TracesTableName:  "otel_traces",
		TTL:              0,
		CreateSchema:     true,
		MaxOpenConns:     defaultMaxOpenConns,
		MaxIdleConns:     defaultMaxIdleConns,
		ConnMaxLifetime:  defaultConnMaxLifetime,
		MetricsTables: MetricTablesConfig{
			Gauge:                metrics.MetricTypeConfig{Name: defaultMetricTableName + defaultGaugeSuffix},
			Sum:                  metrics.MetricTypeConfig{Name: defaultMetricTableName + defaultSumSuffix},
			Summary:              metrics.MetricTypeConfig{Name: defaultMetricTableName + defaultSummarySuffix},
			Histogram:            metrics.MetricTypeConfig{Name: defaultMetricTableName + defaultHistogramSuffix},
			ExponentialHistogram: metrics.MetricTypeConfig{Name: defaultMetricTableName + defaultExpHistogramSuffix},
		},
	}
}

// Validate the MySQL server configuration.
func (cfg *Config) Validate() (err error) {
	if cfg.DSN == "" {
		err = errors.Join(err, errConfigNoDSN)
	}

	// Validate DSN format by attempting to parse it
	// Note: We don't actually connect to the database during validation
	// as the database might not be available at config validation time
	if cfg.DSN != "" {
		testDB, testErr := sql.Open("mysql", string(cfg.DSN))
		if testErr != nil {
			err = errors.Join(err, fmt.Errorf("failed to parse DSN: %w", testErr))
		} else {
			testDB.Close()
		}
	}

	cfg.buildMetricTableNames()

	return err
}

func (cfg *Config) buildMetricTableNames() {
	tableName := defaultMetricTableName

	if cfg.MetricsTableName != "" && !cfg.areMetricTableNamesSet() {
		tableName = cfg.MetricsTableName
	}

	if cfg.MetricsTables.Gauge.Name == "" {
		cfg.MetricsTables.Gauge.Name = tableName + defaultGaugeSuffix
	}
	if cfg.MetricsTables.Sum.Name == "" {
		cfg.MetricsTables.Sum.Name = tableName + defaultSumSuffix
	}
	if cfg.MetricsTables.Summary.Name == "" {
		cfg.MetricsTables.Summary.Name = tableName + defaultSummarySuffix
	}
	if cfg.MetricsTables.Histogram.Name == "" {
		cfg.MetricsTables.Histogram.Name = tableName + defaultHistogramSuffix
	}
	if cfg.MetricsTables.ExponentialHistogram.Name == "" {
		cfg.MetricsTables.ExponentialHistogram.Name = tableName + defaultExpHistogramSuffix
	}
}

func (cfg *Config) areMetricTableNamesSet() bool {
	return cfg.MetricsTables.Gauge.Name != "" ||
		cfg.MetricsTables.Sum.Name != "" ||
		cfg.MetricsTables.Summary.Name != "" ||
		cfg.MetricsTables.Histogram.Name != "" ||
		cfg.MetricsTables.ExponentialHistogram.Name != ""
}

// database returns the preferred database for creating tables and inserting data.
// The config option takes precedence over the DSN's settings.
// Falls back to default if neither are set.
func (cfg *Config) database() string {
	if cfg.Database != "" && cfg.Database != defaultDatabase {
		return cfg.Database
	}

	return defaultDatabase
}

// shouldCreateSchema returns true if the exporter should run the DDL for creating database/tables.
func (cfg *Config) shouldCreateSchema() bool {
	return cfg.CreateSchema
}

// buildDB creates a database connection from the config.
func (cfg *Config) buildDB() (*sql.DB, error) {
	db, err := sql.Open("mysql", string(cfg.DSN))
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(cfg.MaxOpenConns)
	db.SetMaxIdleConns(cfg.MaxIdleConns)
	if cfg.ConnMaxLifetime > 0 {
		db.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}
