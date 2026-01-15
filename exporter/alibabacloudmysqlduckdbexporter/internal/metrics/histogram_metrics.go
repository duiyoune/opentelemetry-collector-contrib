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

type histogramModel struct {
	metricName        string
	metricDescription string
	metricUnit        string
	metadata          *MetricsMetaData
	histogram         pmetric.Histogram
}

type histogramMetrics struct {
	histogramModels []*histogramModel
	insertSQL       string
	count           int
}

func (h *histogramMetrics) insert(ctx context.Context, db *sql.DB) error {
	if h.count == 0 {
		return nil
	}

	processStart := time.Now()

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, h.insertSQL)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	for _, model := range h.histogramModels {
		resAttrJSON, _ := convertAttributesToJSON(model.metadata.ResAttr)
		scopeAttrJSON, _ := convertAttributesToJSON(model.metadata.ScopeInstr.Attributes())
		serviceName := GetServiceName(model.metadata.ResAttr)

		for i := 0; i < model.histogram.DataPoints().Len(); i++ {
			dp := model.histogram.DataPoints().At(i)
			attrsJSON, _ := convertAttributesToJSON(dp.Attributes())
			exemplarsJSON, _ := convertExemplarsToJSON(dp.Exemplars())

			// Convert bucket counts and explicit bounds to JSON
			bucketCounts := make([]uint64, dp.BucketCounts().Len())
			for j := 0; j < dp.BucketCounts().Len(); j++ {
				bucketCounts[j] = dp.BucketCounts().At(j)
			}
			bucketCountsJSON, _ := json.Marshal(bucketCounts)

			explicitBounds := make([]float64, dp.ExplicitBounds().Len())
			for j := 0; j < dp.ExplicitBounds().Len(); j++ {
				explicitBounds[j] = dp.ExplicitBounds().At(j)
			}
			explicitBoundsJSON, _ := json.Marshal(explicitBounds)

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
				string(bucketCountsJSON),
				string(explicitBoundsJSON),
				exemplarsJSON,
				uint32(dp.Flags()),
				dp.Min(),
				dp.Max(),
				int32(model.histogram.AggregationTemporality()),
			)
			if err != nil {
				return fmt.Errorf("failed to insert histogram metric: %w", err)
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	processDuration := time.Since(processStart)
	logger.Debug("insert histogram metrics",
		zap.Int("records", h.count),
		zap.String("total_cost", processDuration.String()))

	return nil
}

func (h *histogramMetrics) Add(resAttr pcommon.Map, resURL string, scopeInstr pcommon.InstrumentationScope, scopeURL string, metrics pmetric.Metric) {
	histogram := metrics.Histogram()
	h.count += histogram.DataPoints().Len()
	h.histogramModels = append(h.histogramModels, &histogramModel{
		metricName:        metrics.Name(),
		metricDescription: metrics.Description(),
		metricUnit:        metrics.Unit(),
		metadata: &MetricsMetaData{
			ResAttr:    resAttr,
			ResURL:     resURL,
			ScopeURL:   scopeURL,
			ScopeInstr: scopeInstr,
		},
		histogram: histogram,
	})
}
