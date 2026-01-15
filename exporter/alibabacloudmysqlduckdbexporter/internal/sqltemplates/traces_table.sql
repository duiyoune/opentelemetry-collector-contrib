CREATE TABLE IF NOT EXISTS `%s`.`%s` (
    `Timestamp` DATETIME(6) NOT NULL,
    `TraceId` VARCHAR(32) NOT NULL,
    `SpanId` VARCHAR(16) NOT NULL,
    `ParentSpanId` VARCHAR(16),
    `TraceState` VARCHAR(256),
    `SpanName` VARCHAR(256) NOT NULL,
    `SpanKind` VARCHAR(32) NOT NULL,
    `ServiceName` VARCHAR(256),
    `ResourceAttributes` JSON,
    `ScopeName` VARCHAR(256),
    `ScopeVersion` VARCHAR(64),
    `SpanAttributes` JSON,
    `Duration` BIGINT UNSIGNED,
    `StatusCode` VARCHAR(32),
    `StatusMessage` TEXT,
    `Events` JSON,
    `Links` JSON,
    INDEX `idx_trace_id` (`TraceId`),
    INDEX `idx_service_name` (`ServiceName`),
    INDEX `idx_span_name` (`SpanName`),
    INDEX `idx_timestamp` (`Timestamp`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
%s
