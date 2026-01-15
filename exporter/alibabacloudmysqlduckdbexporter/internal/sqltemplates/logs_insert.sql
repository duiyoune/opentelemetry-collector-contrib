INSERT INTO `%s`.`%s` (
    `Timestamp`,
    `TimestampTime`,
    `TraceId`,
    `SpanId`,
    `TraceFlags`,
    `SeverityText`,
    `SeverityNumber`,
    `ServiceName`,
    `Body`,
    `ResourceSchemaUrl`,
    `ResourceAttributes`,
    `ScopeSchemaUrl`,
    `ScopeName`,
    `ScopeVersion`,
    `ScopeAttributes`,
    `LogAttributes`
    %s
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?
    %s
)
