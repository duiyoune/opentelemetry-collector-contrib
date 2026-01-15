CREATE TABLE IF NOT EXISTS `%s`.`%s` (
    `ResourceAttributes` JSON,
    `ResourceSchemaUrl` VARCHAR(512),
    `ScopeName` VARCHAR(256),
    `ScopeVersion` VARCHAR(64),
    `ScopeAttributes` JSON,
    `ScopeDroppedAttrCount` INT UNSIGNED,
    `ScopeSchemaUrl` VARCHAR(512),
    `ServiceName` VARCHAR(256),
    `MetricName` VARCHAR(256) NOT NULL,
    `MetricDescription` TEXT,
    `MetricUnit` VARCHAR(64),
    `Attributes` JSON,
    `StartTimeUnix` DATETIME(6),
    `TimeUnix` DATETIME(6) NOT NULL,
    `Count` BIGINT UNSIGNED,
    `Sum` DOUBLE,
    `ValueAtQuantiles` JSON,
    `Flags` INT UNSIGNED,
    INDEX `idx_service_name` (`ServiceName`),
    INDEX `idx_metric_name` (`MetricName`),
    INDEX `idx_time_unix` (`TimeUnix`)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
%s
