// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package metrics // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter/internal/metrics"

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sync"

	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.uber.org/zap"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter/internal/sqltemplates"
)

var supportedMetricTypes = map[pmetric.MetricType]string{
	pmetric.MetricTypeGauge:                sqltemplates.MetricsGaugeCreateTable,
	pmetric.MetricTypeSum:                  sqltemplates.MetricsSumCreateTable,
	pmetric.MetricTypeHistogram:            sqltemplates.MetricsHistogramCreateTable,
	pmetric.MetricTypeExponentialHistogram: sqltemplates.MetricsExpHistogramCreateTable,
	pmetric.MetricTypeSummary:              sqltemplates.MetricsSummaryCreateTable,
}

var logger *zap.Logger

type MetricTablesConfigMapper map[pmetric.MetricType]MetricTypeConfig

type MetricTypeConfig struct {
	Name string `mapstructure:"name"`
}

// MetricsModel is used to group metric data and insert into MySQL
// any type of metrics need implement it.
type MetricsModel interface {
	// Add used to bind MetricsMetaData to a specific metric then put them into a slice
	Add(resAttr pcommon.Map, resURL string, scopeInstr pcommon.InstrumentationScope, scopeURL string, metrics pmetric.Metric)

	// insert is used to insert metric data to MySQL
	insert(ctx context.Context, db *sql.DB) error
}

// MetricsMetaData contain specific metric data
type MetricsMetaData struct {
	ResAttr    pcommon.Map
	ResURL     string
	ScopeURL   string
	ScopeInstr pcommon.InstrumentationScope
}

// SetLogger set a logger instance
func SetLogger(l *zap.Logger) {
	logger = l
}

// NewMetricsTable create metric tables with an expiry time to storage metric telemetry data
func NewMetricsTable(ctx context.Context, tablesConfig MetricTablesConfigMapper, database, engine, ttlExpr string, db *sql.DB) error {
	for key, ddlTemplate := range supportedMetricTypes {
		query := fmt.Sprintf(ddlTemplate, database, tablesConfig[key].Name, ttlExpr)
		if _, err := db.ExecContext(ctx, query); err != nil {
			return fmt.Errorf("exec create metrics table sql: %w", err)
		}
	}
	return nil
}

// NewMetricsModel create a model for contain different metric data
func NewMetricsModel(tablesConfig MetricTablesConfigMapper, database string) map[pmetric.MetricType]MetricsModel {
	return map[pmetric.MetricType]MetricsModel{
		pmetric.MetricTypeGauge: &gaugeMetrics{
			insertSQL: fmt.Sprintf(sqltemplates.MetricsGaugeInsert, database, tablesConfig[pmetric.MetricTypeGauge].Name),
		},
		pmetric.MetricTypeSum: &sumMetrics{
			insertSQL: fmt.Sprintf(sqltemplates.MetricsSumInsert, database, tablesConfig[pmetric.MetricTypeSum].Name),
		},
		pmetric.MetricTypeHistogram: &histogramMetrics{
			insertSQL: fmt.Sprintf(sqltemplates.MetricsHistogramInsert, database, tablesConfig[pmetric.MetricTypeHistogram].Name),
		},
		pmetric.MetricTypeExponentialHistogram: &expHistogramMetrics{
			insertSQL: fmt.Sprintf(sqltemplates.MetricsExpHistogramInsert, database, tablesConfig[pmetric.MetricTypeExponentialHistogram].Name),
		},
		pmetric.MetricTypeSummary: &summaryMetrics{
			insertSQL: fmt.Sprintf(sqltemplates.MetricsSummaryInsert, database, tablesConfig[pmetric.MetricTypeSummary].Name),
		},
	}
}

// InsertMetrics insert metric data into MySQL concurrently
func InsertMetrics(ctx context.Context, db *sql.DB, metricsMap map[pmetric.MetricType]MetricsModel) error {
	errsChan := make(chan error, len(supportedMetricTypes))
	wg := &sync.WaitGroup{}
	for _, m := range metricsMap {
		wg.Add(1)
		go func(m MetricsModel, wg *sync.WaitGroup) {
			errsChan <- m.insert(ctx, db)
			wg.Done()
		}(m, wg)
	}
	wg.Wait()
	close(errsChan)
	var errs error
	for err := range errsChan {
		errs = errors.Join(errs, err)
	}
	return errs
}

// getValue converts int or double value to float64
func getValue(intValue int64, floatValue float64, dataType any) float64 {
	switch t := dataType.(type) {
	case pmetric.ExemplarValueType:
		switch t {
		case pmetric.ExemplarValueTypeDouble:
			return floatValue
		case pmetric.ExemplarValueTypeInt:
			return float64(intValue)
		case pmetric.ExemplarValueTypeEmpty:
			return 0.0
		default:
			logger.Warn("Can't find a suitable value for ExemplarValueType, use 0.0 as default")
			return 0.0
		}
	case pmetric.NumberDataPointValueType:
		switch t {
		case pmetric.NumberDataPointValueTypeDouble:
			return floatValue
		case pmetric.NumberDataPointValueTypeInt:
			return float64(intValue)
		case pmetric.NumberDataPointValueTypeEmpty:
			return 0.0
		default:
			logger.Warn("Can't find a suitable value for NumberDataPointValueType, use 0.0 as default")
			return 0.0
		}
	default:
		logger.Warn("unsupported ValueType, current support: ExemplarValueType, NumberDataPointValueType, use 0.0 as default")
		return 0.0
	}
}

// convertExemplarsToJSON converts exemplars to JSON string
func convertExemplarsToJSON(exemplars pmetric.ExemplarSlice) (string, error) {
	if exemplars.Len() == 0 {
		return "[]", nil
	}

	exemplarList := make([]map[string]interface{}, 0, exemplars.Len())
	for i := 0; i < exemplars.Len(); i++ {
		exemplar := exemplars.At(i)
		exemplarMap := map[string]interface{}{
			"time_unix": exemplar.Timestamp().AsTime().UnixNano(),
			"value":     getValue(exemplar.IntValue(), exemplar.DoubleValue(), exemplar.ValueType()),
		}
		traceID := exemplar.TraceID()
		spanID := exemplar.SpanID()
		if !traceID.IsEmpty() {
			exemplarMap["trace_id"] = fmt.Sprintf("%x", traceID[:])
		}
		if !spanID.IsEmpty() {
			exemplarMap["span_id"] = fmt.Sprintf("%x", spanID[:])
		}
		attrsJSON, err := convertAttributesToJSON(exemplar.FilteredAttributes())
		if err == nil {
			var attrs map[string]interface{}
			if json.Unmarshal([]byte(attrsJSON), &attrs) == nil {
				exemplarMap["filtered_attributes"] = attrs
			}
		}
		exemplarList = append(exemplarList, exemplarMap)
	}

	jsonBytes, err := json.Marshal(exemplarList)
	if err != nil {
		return "[]", err
	}
	return string(jsonBytes), nil
}

// convertAttributesToJSON converts pcommon.Map to JSON string
func convertAttributesToJSON(attributes pcommon.Map) (string, error) {
	if attributes.Len() == 0 {
		return "{}", nil
	}

	m := make(map[string]interface{})
	attributes.Range(func(k string, v pcommon.Value) bool {
		switch v.Type() {
		case pcommon.ValueTypeStr:
			m[k] = v.Str()
		case pcommon.ValueTypeInt:
			m[k] = v.Int()
		case pcommon.ValueTypeDouble:
			m[k] = v.Double()
		case pcommon.ValueTypeBool:
			m[k] = v.Bool()
		}
		return true
	})

	jsonBytes, err := json.Marshal(m)
	if err != nil {
		return "{}", err
	}
	return string(jsonBytes), nil
}
