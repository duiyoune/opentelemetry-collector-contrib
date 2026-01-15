# Alibaba Cloud MySQL/DuckDB Exporter 配置示例

## 快速开始

### 基础配置（仅Logs）

参考 `otel-collector-config.yml`，这是一个最小化的配置示例，仅导出logs数据。

### 完整配置（Traces, Logs, Metrics）

参考 `otel-collector-config-full.yml`，包含所有三种信号类型的配置。

## 配置说明

### DSN格式

MySQL/DuckDB的DSN格式为：
```
user:password@tcp(host:port)/database?params
```

**重要提示：**
- 请将示例中的主机地址替换为您的实际MySQL/DuckDB服务器地址
- 阿里云RDS MySQL的端口通常是 `3306`
- 如果使用DuckDB，连接方式与MySQL相同（兼容MySQL驱动）

### 阿里云RDS MySQL连接示例

```yaml
dsn: "username:password@tcp(rm-xxxxx.mysql.rds.aliyuncs.com:3306)/database?charset=utf8mb4&parseTime=True&loc=Local"
```

### DuckDB连接示例

如果使用DuckDB（本地文件）：
```yaml
dsn: "user:pass@tcp(localhost:3306)/path/to/database.duckdb?charset=utf8mb4&parseTime=True&loc=Local"
```

如果使用DuckDB（内存数据库）：
```yaml
dsn: "user:pass@tcp(localhost:3306)/:memory:?charset=utf8mb4&parseTime=True&loc=Local"
```

## 与ClickHouse配置的对比

| ClickHouse配置 | MySQL/DuckDB配置 | 说明 |
|---------------|------------------|------|
| `endpoint` | `dsn` | MySQL使用DSN格式连接字符串 |
| `username` | 包含在DSN中 | `user:password@tcp(...)` |
| `password` | 包含在DSN中 | `user:password@tcp(...)` |
| `database` | `database` 或包含在DSN中 | 可以单独指定或在DSN中 |
| `logs_table_name` | `logs_table_name` | 相同 |
| `ttl` | `ttl` | 相同（DuckDB支持，MySQL不支持） |
| `create_schema` | `create_schema` | 相同 |

## 使用Docker运行

```bash
# 使用docker-compose
docker-compose up -d

# 或直接运行
docker run -d \
  -p 4317:4317 \
  -p 4318:4318 \
  -v $(pwd)/otel-collector-config.yml:/etc/otel-collector-config.yml \
  otelcontribcol:latest \
  --config=/etc/otel-collector-config.yml
```

## 验证配置

```bash
# 检查配置语法
docker run --rm \
  -v $(pwd)/otel-collector-config.yml:/etc/otel-collector-config.yml \
  otelcontribcol:latest \
  --config=/etc/otel-collector-config.yml \
  --dry-run

# 查看版本和帮助
docker run --rm otelcontribcol:latest --version
docker run --rm otelcontribcol:latest --help
```
