// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package alibabacloudmysqlduckdbexporter

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"github.com/cenkalti/backoff/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/config/configopaque"
	"go.opentelemetry.io/collector/config/configoptional"
	"go.opentelemetry.io/collector/config/configretry"
	"go.opentelemetry.io/collector/config/configtls"
	"go.opentelemetry.io/collector/confmap/confmaptest"
	"go.opentelemetry.io/collector/confmap/xconfmap"
	"go.opentelemetry.io/collector/exporter/exporterhelper"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter/internal/metadata"
	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter/internal/metrics"
)

const defaultDSN = "mysql://user:password@tcp(localhost:3306)/otel?charset=utf8mb4&parseTime=True&loc=Local"

func TestLoadConfig(t *testing.T) {
	t.Parallel()

	cm, err := confmaptest.LoadConf(filepath.Join("testdata", "config.yaml"))
	require.NoError(t, err)

	defaultCfg := createDefaultConfig()
	defaultCfg.(*Config).DSN = configopaque.String(defaultDSN)

	tests := []struct {
		id       component.ID
		expected component.Config
	}{
		{
			id:       component.NewIDWithName(metadata.Type, ""),
			expected: defaultCfg,
		},
		{
			id: component.NewIDWithName(metadata.Type, "full"),
			expected: &Config{
				collectorVersion: "unknown",
				DSN:              configopaque.String(defaultDSN),
				Database:         "otel",
				TTL:              72 * time.Hour,
				LogsTableName:    "otel_logs",
				TracesTableName:  "otel_traces",
				CreateSchema:     true,
				TimeoutSettings: exporterhelper.TimeoutConfig{
					Timeout: 5 * time.Second,
				},
				BackOffConfig: configretry.BackOffConfig{
					Enabled:             true,
					InitialInterval:     5 * time.Second,
					MaxInterval:         30 * time.Second,
					MaxElapsedTime:      300 * time.Second,
					RandomizationFactor: backoff.DefaultRandomizationFactor,
					Multiplier:          backoff.DefaultMultiplier,
				},
				MetricsTables: MetricTablesConfig{
					Gauge:                metrics.MetricTypeConfig{Name: "otel_metrics_custom_gauge"},
					Sum:                  metrics.MetricTypeConfig{Name: "otel_metrics_custom_sum"},
					Summary:              metrics.MetricTypeConfig{Name: "otel_metrics_custom_summary"},
					Histogram:            metrics.MetricTypeConfig{Name: "otel_metrics_custom_histogram"},
					ExponentialHistogram: metrics.MetricTypeConfig{Name: "otel_metrics_custom_exp_histogram"},
				},
				MaxOpenConns:    defaultMaxOpenConns,
				MaxIdleConns:    defaultMaxIdleConns,
				ConnMaxLifetime: defaultConnMaxLifetime,
				TLS: configtls.ClientConfig{
					Config: configtls.Config{
						CertFile: "client.crt",
						KeyFile:  "client.key",
					},
				},
				QueueSettings: configoptional.Some(func() exporterhelper.QueueBatchConfig {
					queue := exporterhelper.NewDefaultQueueConfig()
					queue.NumConsumers = 10
					queue.QueueSize = 100
					return queue
				}()),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.id.String(), func(t *testing.T) {
			factory := NewFactory()
			cfg := factory.CreateDefaultConfig()

			sub, err := cm.Sub(tt.id.String())
			require.NoError(t, err)
			require.NoError(t, sub.Unmarshal(cfg))

			assert.NoError(t, xconfmap.Validate(cfg))
			// Skip Validate() as it requires actual database connection
			// The config structure validation is sufficient
			assert.Equal(t, tt.expected, cfg)
		})
	}
}

func withDefaultConfig(fns ...func(*Config)) *Config {
	cfg := createDefaultConfig().(*Config)
	for _, fn := range fns {
		fn(cfg)
	}
	return cfg
}

func TestBuildMetricMetricTableNames(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
		want Config
	}{
		{
			name: "nothing set",
			cfg:  Config{},
			want: Config{
				MetricsTables: MetricTablesConfig{
					Gauge:                metrics.MetricTypeConfig{Name: "otel_metrics_gauge"},
					Sum:                  metrics.MetricTypeConfig{Name: "otel_metrics_sum"},
					Summary:              metrics.MetricTypeConfig{Name: "otel_metrics_summary"},
					Histogram:            metrics.MetricTypeConfig{Name: "otel_metrics_histogram"},
					ExponentialHistogram: metrics.MetricTypeConfig{Name: "otel_metrics_exponential_histogram"},
				},
			},
		},
		{
			name: "only metric_table_name set",
			cfg: Config{
				MetricsTableName: "table_name",
			},
			want: Config{
				MetricsTableName: "table_name",
				MetricsTables: MetricTablesConfig{
					Gauge:                metrics.MetricTypeConfig{Name: "table_name_gauge"},
					Sum:                  metrics.MetricTypeConfig{Name: "table_name_sum"},
					Summary:              metrics.MetricTypeConfig{Name: "table_name_summary"},
					Histogram:            metrics.MetricTypeConfig{Name: "table_name_histogram"},
					ExponentialHistogram: metrics.MetricTypeConfig{Name: "table_name_exponential_histogram"},
				},
			},
		},
		{
			name: "only metric_tables set fully",
			cfg: Config{
				MetricsTables: MetricTablesConfig{
					Gauge:                metrics.MetricTypeConfig{Name: "table_name_gauge"},
					Sum:                  metrics.MetricTypeConfig{Name: "table_name_sum"},
					Summary:              metrics.MetricTypeConfig{Name: "table_name_summary"},
					Histogram:            metrics.MetricTypeConfig{Name: "table_name_histogram"},
					ExponentialHistogram: metrics.MetricTypeConfig{Name: "table_name_exponential_histogram"},
				},
			},
			want: Config{
				MetricsTables: MetricTablesConfig{
					Gauge:                metrics.MetricTypeConfig{Name: "table_name_gauge"},
					Sum:                  metrics.MetricTypeConfig{Name: "table_name_sum"},
					Summary:              metrics.MetricTypeConfig{Name: "table_name_summary"},
					Histogram:            metrics.MetricTypeConfig{Name: "table_name_histogram"},
					ExponentialHistogram: metrics.MetricTypeConfig{Name: "table_name_exponential_histogram"},
				},
			},
		},
		{
			name: "only metric_tables set partially",
			cfg: Config{
				MetricsTables: MetricTablesConfig{
					Summary:              metrics.MetricTypeConfig{Name: "table_name_summary"},
					Histogram:            metrics.MetricTypeConfig{Name: "table_name_histogram"},
					ExponentialHistogram: metrics.MetricTypeConfig{Name: "table_name_exp_histogram"},
				},
			},
			want: Config{
				MetricsTables: MetricTablesConfig{
					Gauge:                metrics.MetricTypeConfig{Name: "otel_metrics_gauge"},
					Sum:                  metrics.MetricTypeConfig{Name: "otel_metrics_sum"},
					Summary:              metrics.MetricTypeConfig{Name: "table_name_summary"},
					Histogram:            metrics.MetricTypeConfig{Name: "table_name_histogram"},
					ExponentialHistogram: metrics.MetricTypeConfig{Name: "table_name_exp_histogram"},
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.cfg.buildMetricTableNames()
			require.Equal(t, tt.want, tt.cfg)
		})
	}
}

func TestAreMetricTableNamesSet(t *testing.T) {
	cfg := Config{}
	require.False(t, cfg.areMetricTableNamesSet())

	cfg = Config{
		MetricsTables: MetricTablesConfig{
			Gauge: metrics.MetricTypeConfig{Name: "gauge"},
		},
	}
	require.True(t, cfg.areMetricTableNamesSet())
}

func TestShouldCreateSchema(t *testing.T) {
	t.Parallel()

	caseDefault := createDefaultConfig().(*Config)
	caseCreateSchemaTrue := createDefaultConfig().(*Config)
	caseCreateSchemaTrue.CreateSchema = true
	caseCreateSchemaFalse := createDefaultConfig().(*Config)
	caseCreateSchemaFalse.CreateSchema = false

	tests := []struct {
		name     string
		input    *Config
		expected bool
	}{
		{
			name:     "default",
			input:    caseDefault,
			expected: true,
		},
		{
			name:     "true",
			input:    caseCreateSchemaTrue,
			expected: true,
		},
		{
			name:     "false",
			input:    caseCreateSchemaFalse,
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("ShouldCreateSchema case %s", tt.name), func(t *testing.T) {
			assert.NoError(t, xconfmap.Validate(tt))
			assert.Equal(t, tt.expected, tt.input.shouldCreateSchema())
		})
	}
}

func TestConfigDatabase(t *testing.T) {
	t.Parallel()

	caseDefault := createDefaultConfig().(*Config)
	caseDefault.DSN = configopaque.String(defaultDSN)

	caseDatabaseSet := createDefaultConfig().(*Config)
	caseDatabaseSet.DSN = configopaque.String(defaultDSN)
	caseDatabaseSet.Database = "otel"

	caseDatabaseSetToDefault := createDefaultConfig().(*Config)
	caseDatabaseSetToDefault.DSN = configopaque.String(defaultDSN)
	caseDatabaseSetToDefault.Database = defaultDatabase

	tests := []struct {
		name     string
		input    *Config
		expected string
	}{
		{
			name:     "default config returns default database",
			input:    caseDefault,
			expected: defaultDatabase,
		},
		{
			name:     "config database takes precedence",
			input:    caseDatabaseSet,
			expected: "otel",
		},
		{
			name:     "config database set to default falls back to default",
			input:    caseDatabaseSetToDefault,
			expected: defaultDatabase,
		},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("database case %s", tt.name), func(t *testing.T) {
			result := tt.input.database()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		config  *Config
		wantErr bool
	}{
		{
			name: "valid config",
			config: &Config{
				DSN: configopaque.String(defaultDSN),
			},
			wantErr: false,
		},
		{
			name: "missing DSN",
			config: &Config{
				DSN: "",
			},
			wantErr: true,
		},
		{
			name: "invalid DSN format",
			config: &Config{
				DSN: configopaque.String("invalid-dsn-format"),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.config.Validate()
			if tt.wantErr {
				assert.Error(t, err)
			} else {
				// Validate() only checks DSN format, not actual connection
				assert.NoError(t, err)
			}
		})
	}
}
