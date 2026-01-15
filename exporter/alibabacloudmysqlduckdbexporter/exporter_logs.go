// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package alibabacloudmysqlduckdbexporter // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter"

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"go.opentelemetry.io/collector/component"
	"go.opentelemetry.io/collector/pdata/plog"
	"go.uber.org/zap"

	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter/internal"
	"github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter/internal/sqltemplates"
	"github.com/open-telemetry/opentelemetry-collector-contrib/internal/coreinternal/traceutil"
)

type logsExporter struct {
	db             *sql.DB
	insertSQL      string
	schemaFeatures struct {
		EventName bool
	}

	logger *zap.Logger
	cfg    *Config
}

func newLogsExporter(logger *zap.Logger, cfg *Config) *logsExporter {
	return &logsExporter{
		logger: logger,
		cfg:    cfg,
	}
}

func (e *logsExporter) start(ctx context.Context, _ component.Host) error {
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

		if err := createLogsTable(ctx, e.cfg, e.db); err != nil {
			return err
		}
	}

	err = e.detectSchemaFeatures(ctx)
	if err != nil {
		return fmt.Errorf("schema detection: %w", err)
	}

	e.renderInsertLogsSQL()

	return nil
}

const (
	logsColumnEventName = "EventName"
)

func (e *logsExporter) detectSchemaFeatures(ctx context.Context) error {
	columnNames, err := internal.GetTableColumns(ctx, e.db, e.cfg.database(), e.cfg.LogsTableName)
	if err != nil {
		return err
	}

	for _, name := range columnNames {
		if name == logsColumnEventName {
			e.schemaFeatures.EventName = true
		}
	}

	return nil
}

func (e *logsExporter) shutdown(_ context.Context) error {
	if e.db != nil {
		return e.db.Close()
	}
	return nil
}

func (e *logsExporter) pushLogsData(ctx context.Context, ld plog.Logs) error {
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

	var logCount int
	rsLogs := ld.ResourceLogs()
	rsLen := rsLogs.Len()
	for i := range rsLen {
		logs := rsLogs.At(i)
		res := logs.Resource()
		resURL := logs.SchemaUrl()
		resAttr := res.Attributes()
		serviceName := internal.GetServiceName(resAttr)
		resAttrJSON, err := internal.AttributesToJSON(resAttr)
		if err != nil {
			e.logger.Warn("failed to convert resource attributes to JSON", zap.Error(err))
			resAttrJSON = "{}"
		}

		slLen := logs.ScopeLogs().Len()
		for j := range slLen {
			scopeLog := logs.ScopeLogs().At(j)
			scopeURL := scopeLog.SchemaUrl()
			scopeLogScope := scopeLog.Scope()
			scopeName := scopeLogScope.Name()
			scopeVersion := scopeLogScope.Version()
			scopeLogRecords := scopeLog.LogRecords()
			scopeAttrJSON, err := internal.AttributesToJSON(scopeLogScope.Attributes())
			if err != nil {
				e.logger.Warn("failed to convert scope attributes to JSON", zap.Error(err))
				scopeAttrJSON = "{}"
			}

			slrLen := scopeLogRecords.Len()
			for k := range slrLen {
				r := scopeLogRecords.At(k)
				logAttrJSON, err := internal.AttributesToJSON(r.Attributes())
				if err != nil {
					e.logger.Warn("failed to convert log attributes to JSON", zap.Error(err))
					logAttrJSON = "{}"
				}

				timestamp := r.Timestamp()
				if timestamp == 0 {
					timestamp = r.ObservedTimestamp()
				}

				columnValues := []interface{}{
					timestamp.AsTime(),
					timestamp.AsTime(),
					traceutil.TraceIDToHexOrEmptyString(r.TraceID()),
					traceutil.SpanIDToHexOrEmptyString(r.SpanID()),
					uint8(r.Flags()),
					r.SeverityText(),
					uint8(r.SeverityNumber()),
					serviceName,
					r.Body().AsString(),
					resURL,
					resAttrJSON,
					scopeURL,
					scopeName,
					scopeVersion,
					scopeAttrJSON,
					logAttrJSON,
				}

				if e.schemaFeatures.EventName {
					columnValues = append(columnValues, r.EventName())
				}

				_, err = stmt.ExecContext(ctx, columnValues...)
				if err != nil {
					return fmt.Errorf("failed to insert log row: %w", err)
				}

				logCount++
			}
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	processDuration := time.Since(processStart)
	e.logger.Debug("insert logs",
		zap.Int("records", logCount),
		zap.String("total_cost", processDuration.String()))

	return nil
}

func (e *logsExporter) renderInsertLogsSQL() {
	var featureColumnNames strings.Builder
	var featureColumnPositions strings.Builder

	if e.schemaFeatures.EventName {
		featureColumnNames.WriteString(", `EventName`")
		featureColumnPositions.WriteString(", ?")
	}

	e.insertSQL = fmt.Sprintf(sqltemplates.LogsInsert, e.cfg.database(), e.cfg.LogsTableName, featureColumnNames.String(), featureColumnPositions.String())
}

func renderCreateLogsTableSQL(cfg *Config) string {
	ttlExpr := internal.GenerateTTLExpr(cfg.TTL, "TimestampTime")
	return fmt.Sprintf(sqltemplates.LogsCreateTable,
		cfg.database(), cfg.LogsTableName, ttlExpr)
}

func createLogsTable(ctx context.Context, cfg *Config, db *sql.DB) error {
	sql := renderCreateLogsTableSQL(cfg)
	if _, err := db.ExecContext(ctx, sql); err != nil {
		return fmt.Errorf("exec create logs table sql: %w", err)
	}
	return nil
}
