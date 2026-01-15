# Alibaba Cloud MySQL/DuckDB Exporter

The Alibaba Cloud MySQL/DuckDB Exporter exports OpenTelemetry traces, logs, and metrics to MySQL or DuckDB databases. Since DuckDB is fully compatible with MySQL drivers, this exporter can work with both MySQL and DuckDB databases.

## Configuration

The following configuration options are available:

```yaml
exporters:
  alibabacloudmysqlduckdb:
    # DSN is the MySQL connection string (Data Source Name).
    # Format: user:password@tcp(host:port)/database?params
    dsn: "user:password@tcp(localhost:3306)/otel?charset=utf8mb4&parseTime=True&loc=Local"
    
    # Database is the database name to export. If not specified, will use the database from DSN.
    database: "otel"
    
    # TLS configuration for connecting to MySQL
    tls:
      # cert_file: "/path/to/cert.pem"
      # key_file: "/path/to/key.pem"
      # ca_file: "/path/to/ca.pem"
      # insecure: false
      # insecure_skip_verify: false
    
    # Table names
    logs_table_name: "otel_logs"
    traces_table_name: "otel_traces"
    metrics_table_name: "otel_metrics"  # Deprecated, use metrics_tables instead
    
    # Metrics tables configuration
    metrics_tables:
      gauge:
        name: "otel_metrics_gauge"
      sum:
        name: "otel_metrics_sum"
      summary:
        name: "otel_metrics_summary"
      histogram:
        name: "otel_metrics_histogram"
      exponential_histogram:
        name: "otel_metrics_exponential_histogram"
    
    # TTL (Time To Live) for data retention. Note: MySQL doesn't support TTL natively.
    # This is for DuckDB compatibility. Format: 30m, 48h, etc. 0 means no TTL.
    ttl: 0
    
    # Create schema automatically (database and tables)
    create_schema: true
    
    # Connection pool settings
    max_open_conns: 10
    max_idle_conns: 5
    conn_max_lifetime: 5m
    
    # Timeout settings
    timeout: 5s
    
    # Retry configuration
    retry_on_failure:
      enabled: true
      initial_interval: 5s
      max_interval: 30s
      max_elapsed_time: 300s
    
    # Queue configuration
    sending_queue:
      enabled: true
      num_consumers: 10
      queue_size: 1000
```

## Example Configuration

```yaml
receivers:
  otlp:
    protocols:
      grpc:
        endpoint: 0.0.0.0:4317
      http:
        endpoint: 0.0.0.0:4318

exporters:
  alibabacloudmysqlduckdb:
    dsn: "otel:otel@tcp(localhost:3306)/otel?charset=utf8mb4&parseTime=True&loc=Local"
    database: "otel"
    create_schema: true

service:
  pipelines:
    traces:
      receivers: [otlp]
      exporters: [alibabacloudmysqlduckdb]
    logs:
      receivers: [otlp]
      exporters: [alibabacloudmysqlduckdb]
    metrics:
      receivers: [otlp]
      exporters: [alibabacloudmysqlduckdb]
```

## Database Schema

The exporter automatically creates the following tables:

### Traces Table (`otel_traces`)
- `Timestamp`: DateTime
- `TraceId`: String
- `SpanId`: String
- `ParentSpanId`: String
- `TraceState`: String
- `SpanName`: String
- `SpanKind`: String
- `ServiceName`: String
- `ResourceAttributes`: JSON
- `ScopeName`: String
- `ScopeVersion`: String
- `SpanAttributes`: JSON
- `Duration`: BigInt
- `StatusCode`: String
- `StatusMessage`: Text
- `Events`: JSON
- `Links`: JSON

### Logs Table (`otel_logs`)
- `Timestamp`: DateTime
- `TimestampTime`: DateTime
- `TraceId`: String
- `SpanId`: String
- `TraceFlags`: TinyInt
- `SeverityText`: String
- `SeverityNumber`: TinyInt
- `ServiceName`: String
- `Body`: Text
- `ResourceSchemaUrl`: String
- `ResourceAttributes`: JSON
- `ScopeSchemaUrl`: String
- `ScopeName`: String
- `ScopeVersion`: String
- `ScopeAttributes`: JSON
- `LogAttributes`: JSON
- `EventName`: String (optional)

### Metrics Tables
The exporter creates separate tables for different metric types:
- `otel_metrics_gauge`: Gauge metrics
- `otel_metrics_sum`: Sum metrics
- `otel_metrics_summary`: Summary metrics
- `otel_metrics_histogram`: Histogram metrics
- `otel_metrics_exponential_histogram`: Exponential histogram metrics

## Features

- **Full MySQL/DuckDB Compatibility**: Works with both MySQL and DuckDB databases
- **Automatic Schema Creation**: Automatically creates database and tables if `create_schema` is enabled
- **JSON Support**: Uses JSON columns for attributes, events, and links
- **Connection Pooling**: Configurable connection pool settings
- **Retry and Queue**: Built-in retry and queue mechanisms for reliable data export
- **All Signal Types**: Supports traces, logs, and metrics

## Requirements

- MySQL 5.7+ or DuckDB
- Go 1.24.0+

## Notes

- The exporter uses MySQL's JSON column type for storing complex data structures
- TTL (Time To Live) is supported for DuckDB but not natively for MySQL
- The exporter uses transactions for batch inserts to ensure data consistency
- All timestamps are stored in UTC
