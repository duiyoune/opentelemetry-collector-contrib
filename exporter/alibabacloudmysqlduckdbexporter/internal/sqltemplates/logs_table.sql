CREATE TABLE IF NOT EXISTS `%s`.`%s` (
    `Timestamp` DATETIME(6) NOT NULL,
    `TimestampTime` DATETIME NOT NULL,
    `TraceId` VARCHAR(32),
    `SpanId` VARCHAR(16),
    `TraceFlags` TINYINT UNSIGNED,
    `SeverityText` VARCHAR(32),
    `SeverityNumber` TINYINT UNSIGNED,
    `ServiceName` VARCHAR(256),
    `Body` TEXT,
    `ResourceSchemaUrl` VARCHAR(512),
    `ResourceAttributes` JSON,
    `ScopeSchemaUrl` VARCHAR(512),
    `ScopeName` VARCHAR(256),
    `ScopeVersion` VARCHAR(64),
    `ScopeAttributes` JSON,
    `LogAttributes` JSON,
    `EventName` VARCHAR(256),
    INDEX `idx_trace_id` (`TraceId`),
    INDEX `idx_service_name` (`ServiceName`),
    INDEX `idx_timestamp` (`TimestampTime`),
    INDEX `idx_severity` (`SeverityText`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
%s
