// Copyright The OpenTelemetry Authors
// SPDX-License-Identifier: Apache-2.0

package internal // import "github.com/open-telemetry/opentelemetry-collector-contrib/exporter/alibabacloudmysqlduckdbexporter/internal"

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

const DefaultDatabase = "default"

// CreateDatabase runs the DDL for creating a database.
func CreateDatabase(ctx context.Context, db *sql.DB, database string) error {
	if database == DefaultDatabase {
		return nil
	}

	ddl := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s`", database)
	_, err := db.ExecContext(ctx, ddl)
	if err != nil {
		return fmt.Errorf("create database: %w", err)
	}

	return nil
}

// GetTableColumns returns the column names on a table for schema detection.
func GetTableColumns(ctx context.Context, db *sql.DB, database, table string) ([]string, error) {
	query := fmt.Sprintf("SELECT COLUMN_NAME FROM INFORMATION_SCHEMA.COLUMNS WHERE TABLE_SCHEMA = ? AND TABLE_NAME = ?")
	rows, err := db.QueryContext(ctx, query, database, table)
	if err != nil {
		return nil, fmt.Errorf("get table columns: %w", err)
	}
	defer rows.Close()

	var columnNames []string
	for rows.Next() {
		var columnName string
		if err := rows.Scan(&columnName); err != nil {
			return nil, fmt.Errorf("scan table column: %w", err)
		}
		columnNames = append(columnNames, columnName)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("get table columns rows error: %w", err)
	}

	return columnNames, nil
}

// GenerateTTLExpr generates a TTL expression for MySQL/DuckDB table.
// Note: MySQL doesn't support TTL natively, but DuckDB does.
// For MySQL, this returns empty string. For DuckDB, it generates appropriate TTL syntax.
func GenerateTTLExpr(ttl time.Duration, timeField string) string {
	if ttl > 0 {
		switch {
		case ttl%(24*time.Hour) == 0:
			return fmt.Sprintf(`TTL %s + INTERVAL %d DAY`, timeField, ttl/(24*time.Hour))
		case ttl%time.Hour == 0:
			return fmt.Sprintf(`TTL %s + INTERVAL %d HOUR`, timeField, ttl/time.Hour)
		case ttl%time.Minute == 0:
			return fmt.Sprintf(`TTL %s + INTERVAL %d MINUTE`, timeField, ttl/time.Minute)
		default:
			return fmt.Sprintf(`TTL %s + INTERVAL %d SECOND`, timeField, ttl/time.Second)
		}
	}
	return ""
}
