// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package alibabacloudmysqlduckdbexporter // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter"

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/pdata/ptrace"
	"go.uber.org/zap"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter/internal"
	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter/internal/sqltemplates"
	"github.com/open-telemetry/opentelemetry-collector-contrib/internal/coreinternal/traceutil"
)

type tracesExporter struct {
	db        *sql.DB
	insertSQL string

	logger *zap.Logger
	cfg    *Config
}

func newTracesExporter(logger *zap.Logger, cfg *Config) *tracesExporter {
	return &tracesExporter{
		insertSQL: renderInsertTracesSQL(cfg),
		logger:    logger,
		cfg:       cfg,
	}
}

func (e *tracesExporter) start(ctx context.Context, _ component.Host) error {
	db, err := e.cfg.buildDB()
	if err != nil {
		return err
	}
	e.db = db

	if e.cfg.shouldCreateSchema() {
		database := e.cfg.database()
		if err := internal.CreateDatabase(ctx, e.db, database); err != nil {
			return err
		}

		if err := createTraceTables(ctx, e.cfg, e.db); err != nil {
			return err
		}
	}

	return nil
}

func (e *tracesExporter) shutdown(_ context.Context) error {
	if e.db != nil {
		return e.db.Close()
	}
	return nil
}

func (e *tracesExporter) pushTraceData(ctx context.Context, td ptrace.Traces) error {
	processStart := time.Now()

	tx, err := e.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.PrepareContext(ctx, e.insertSQL)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	var spanCount int
	rsSpans := td.ResourceSpans()
	rsLen := rsSpans.Len()
	for i := range rsLen {
		spans := rsSpans.At(i)
		res := spans.Resource()
		resAttr := res.Attributes()
		serviceName := internal.GetServiceName(resAttr)
		resAttrJSON, err := internal.AttributesToJSON(res.Attributes())
		if err != nil {
			e.logger.Warn("failed to convert resource attributes to JSON", zap.Error(err))
			resAttrJSON = "{}"
		}

		ssRootLen := spans.ScopeSpans().Len()
		for j := range ssRootLen {
			scopeSpanRoot := spans.ScopeSpans().At(j)
			scopeSpanScope := scopeSpanRoot.Scope()
			scopeName := scopeSpanScope.Name()
			scopeVersion := scopeSpanScope.Version()
			scopeSpans := scopeSpanRoot.Spans()

			ssLen := scopeSpans.Len()
			for k := range ssLen {
				span := scopeSpans.At(k)
				spanStatus := span.Status()
				spanDurationNanos := span.EndTimestamp() - span.StartTimestamp()
				spanAttrJSON, err := internal.AttributesToJSON(span.Attributes())
				if err != nil {
					e.logger.Warn("failed to convert span attributes to JSON", zap.Error(err))
					spanAttrJSON = "{}"
				}

				eventsJSON, err := convertEventsToJSON(span.Events())
				if err != nil {
					e.logger.Warn("failed to convert events to JSON", zap.Error(err))
					eventsJSON = "[]"
				}

				linksJSON, err := convertLinksToJSON(span.Links())
				if err != nil {
					e.logger.Warn("failed to convert links to JSON", zap.Error(err))
					linksJSON = "[]"
				}

				_, err = stmt.ExecContext(ctx,
					span.StartTimestamp().AsTime(),
					traceutil.TraceIDToHexOrEmptyString(span.TraceID()),
					traceutil.SpanIDToHexOrEmptyString(span.SpanID()),
					traceutil.SpanIDToHexOrEmptyString(span.ParentSpanID()),
					span.TraceState().AsRaw(),
					span.Name(),
					span.Kind().String(),
					serviceName,
					resAttrJSON,
					scopeName,
					scopeVersion,
					spanAttrJSON,
					spanDurationNanos,
					spanStatus.Code().String(),
					spanStatus.Message(),
					eventsJSON,
					linksJSON,
				)
				if err != nil {
					return fmt.Errorf("failed to insert trace row: %w", err)
				}

				spanCount++
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	processDuration := time.Since(processStart)
	e.logger.Debug("insert traces",
		zap.Int("records", spanCount),
		zap.String("total_cost", processDuration.String()))

	return nil
}

func convertEventsToJSON(events ptrace.SpanEventSlice) (string, error) {
	if events.Len() == 0 {
		return "[]", nil
	}

	eventList := make([]map[string]interface{}, 0, events.Len())
	for i := 0; i < events.Len(); i++ {
		event := events.At(i)
		eventMap := map[string]interface{}{
			"timestamp": event.Timestamp().AsTime().UnixNano(),
			"name":      event.Name(),
		}
		attrsJSON, err := internal.AttributesToJSON(event.Attributes())
		if err == nil {
			var attrs map[string]interface{}
			if json.Unmarshal([]byte(attrsJSON), &attrs) == nil {
				eventMap["attributes"] = attrs
			}
		}
		eventList = append(eventList, eventMap)
	}

	jsonBytes, err := json.Marshal(eventList)
	if err != nil {
		return "[]", err
	}
	return string(jsonBytes), nil
}

func convertLinksToJSON(links ptrace.SpanLinkSlice) (string, error) {
	if links.Len() == 0 {
		return "[]", nil
	}

	linkList := make([]map[string]interface{}, 0, links.Len())
	for i := 0; i < links.Len(); i++ {
		link := links.At(i)
		linkMap := map[string]interface{}{
			"trace_id":    traceutil.TraceIDToHexOrEmptyString(link.TraceID()),
			"span_id":     traceutil.SpanIDToHexOrEmptyString(link.SpanID()),
			"trace_state": link.TraceState().AsRaw(),
		}
		attrsJSON, err := internal.AttributesToJSON(link.Attributes())
		if err == nil {
			var attrs map[string]interface{}
			if json.Unmarshal([]byte(attrsJSON), &attrs) == nil {
				linkMap["attributes"] = attrs
			}
		}
		linkList = append(linkList, linkMap)
	}

	jsonBytes, err := json.Marshal(linkList)
	if err != nil {
		return "[]", err
	}
	return string(jsonBytes), nil
}

func renderInsertTracesSQL(cfg *Config) string {
	return fmt.Sprintf(sqltemplates.TracesInsert, cfg.database(), cfg.TracesTableName)
}

func renderCreateTracesTableSQL(cfg *Config) string {
	ttlExpr := internal.GenerateTTLExpr(cfg.TTL, "Timestamp")
	return fmt.Sprintf(sqltemplates.TracesCreateTable,
		cfg.database(), cfg.TracesTableName, ttlExpr)
}

func createTraceTables(ctx context.Context, cfg *Config, db *sql.DB) error {
	sql := renderCreateTracesTableSQL(cfg)
	if _, err := db.ExecContext(ctx, sql); err != nil {
		return fmt.Errorf("exec create traces table sql: %w", err)
	}
	return nil
}
