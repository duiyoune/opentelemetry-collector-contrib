// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package metrics // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter/internal/metrics"

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"go.opentelemetry.io/collector/pdata/pcommon"
	"go.opentelemetry.io/collector/pdata/pmetric"
	"go.uber.org/zap"
)

type expHistogramModel struct {
	metricName        string
	metricDescription string
	metricUnit        string
	metadata          *MetricsMetaData
	expHistogram      pmetric.ExponentialHistogram
}

type expHistogramMetrics struct {
	expHistogramModels []*expHistogramModel
	insertSQL          string
	count              int
}

func (e *expHistogramMetrics) insert(ctx context.Context, db *sql.DB) error {
	if e.count == 0 {
		return nil
	}

	processStart := time.Now()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, e.insertSQL)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, model := range e.expHistogramModels {
		resAttrJSON, _ := convertAttributesToJSON(model.metadata.ResAttr)
		scopeAttrJSON, _ := convertAttributesToJSON(model.metadata.ScopeInstr.Attributes())
		serviceName := GetServiceName(model.metadata.ResAttr)

		for i := 0; i < model.expHistogram.DataPoints().Len(); i++ {
			dp := model.expHistogram.DataPoints().At(i)
			attrsJSON, _ := convertAttributesToJSON(dp.Attributes())
			exemplarsJSON, _ := convertExemplarsToJSON(dp.Exemplars())

			// Convert bucket counts to JSON
			positiveBucketCounts := make([]uint64, dp.Positive().BucketCounts().Len())
			for j := 0; j < dp.Positive().BucketCounts().Len(); j++ {
				positiveBucketCounts[j] = dp.Positive().BucketCounts().At(j)
			}
			positiveBucketCountsJSON, _ := json.Marshal(positiveBucketCounts)

			negativeBucketCounts := make([]uint64, dp.Negative().BucketCounts().Len())
			for j := 0; j < dp.Negative().BucketCounts().Len(); j++ {
				negativeBucketCounts[j] = dp.Negative().BucketCounts().At(j)
			}
			negativeBucketCountsJSON, _ := json.Marshal(negativeBucketCounts)

			_, err = stmt.ExecContext(ctx,
				resAttrJSON,
				model.metadata.ResURL,
				model.metadata.ScopeInstr.Name(),
				model.metadata.ScopeInstr.Version(),
				scopeAttrJSON,
				model.metadata.ScopeInstr.DroppedAttributesCount(),
				model.metadata.ScopeURL,
				serviceName,
				model.metricName,
				model.metricDescription,
				model.metricUnit,
				attrsJSON,
				dp.StartTimestamp().AsTime(),
				dp.Timestamp().AsTime(),
				dp.Count(),
				dp.Sum(),
				int32(dp.Scale()),
				dp.ZeroCount(),
				int32(dp.Positive().Offset()),
				string(positiveBucketCountsJSON),
				int32(dp.Negative().Offset()),
				string(negativeBucketCountsJSON),
				exemplarsJSON,
				uint32(dp.Flags()),
				dp.Min(),
				dp.Max(),
				int32(model.expHistogram.AggregationTemporality()),
			)
			if err != nil {
				return fmt.Errorf("failed to insert exponential histogram metric: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	processDuration := time.Since(processStart)
	logger.Debug("insert exponential histogram metrics",
		zap.Int("records", e.count),
		zap.String("total_cost", processDuration.String()))

	return nil
}

func (e *expHistogramMetrics) Add(resAttr pcommon.Map, resURL string, scopeInstr pcommon.InstrumentationScope, scopeURL string, metrics pmetric.Metric) {
	expHistogram := metrics.ExponentialHistogram()
	e.count += expHistogram.DataPoints().Len()
	e.expHistogramModels = append(e.expHistogramModels, &expHistogramModel{
		metricName:        metrics.Name(),
		metricDescription: metrics.Description(),
		metricUnit:        metrics.Unit(),
		metadata: &MetricsMetaData{
			ResAttr:    resAttr,
			ResURL:     resURL,
			ScopeURL:   scopeURL,
			ScopeInstr: scopeInstr,
		},
		expHistogram: expHistogram,
	})
}
