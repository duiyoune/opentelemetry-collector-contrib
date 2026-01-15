# Docker 构建说明

这个仓库可以构建包含 `alibabacloudmysqlduckdbexporter` 的 Docker 镜像。

## 构建 Docker 镜像

### 方法 1: 使用 Makefile（推荐）

由于 `alibabacloudmysqlduckdbexporter` 已经注册到 `cmd/otelcontribcol/builder-config.yaml` 中，构建主程序时会自动包含该 exporter。

```bash
# 从项目根目录执行
make docker-otelcontribcol
```

这会：
1. 生成 otelcontribcol 配置（包含所有注册的 exporter）
2. 构建 Linux 二进制文件
3. 使用 `cmd/otelcontribcol/Dockerfile` 构建 Docker 镜像
4. 镜像标签为 `otelcontribcol:latest`

### 方法 2: 手动构建

```bash
# 1. 生成配置（包含新exporter）
make genotelcontribcol

# 2. 构建 Linux 二进制
GOOS=linux GOARCH=amd64 make otelcontribcol

# 3. 复制二进制到 Dockerfile 目录
cp ./bin/otelcontribcol_linux_amd64 ./cmd/otelcontribcol/otelcontribcol

# 4. 构建 Docker 镜像
cd cmd/otelcontribcol
docker build --platform linux/amd64 -t otelcontribcol:latest .

# 5. 清理临时文件
rm ./cmd/otelcontribcol/otelcontribcol
```

## 验证镜像

```bash
# 查看镜像
docker images | grep otelcontribcol

# 运行容器查看版本
docker run --rm otelcontribcol:latest --version

# 查看帮助信息（确认exporter已包含）
docker run --rm otelcontribcol:latest --help
```

## 使用 Docker Compose

可以参考 `exporter/clickhouseexporter/example/docker-compose.yml` 创建一个示例：

```yaml
version: "3"

services:
  otelcollector:
    image: otelcontribcol:latest
    container_name: otel
    command:
      - "--config=/etc/otel-collector-config.yml"
    volumes:
      - ./otel-collector-config.yml:/etc/otel-collector-config.yml
    ports:
      - "4317:4317"   # OTLP receiver
      - "4318:4318"   # OTLP HTTP receiver
    depends_on:
      - mysql

  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: root
      MYSQL_DATABASE: otel
      MYSQL_USER: otel
      MYSQL_PASSWORD: otel
    ports:
      - "3306:3306"
    healthcheck:
      test: ["CMD", "mysqladmin", "ping", "-h", "localhost"]
      interval: 10s
      timeout: 5s
      retries: 5
```

## 配置文件示例

`otel-collector-config.yml`:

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
    dsn: "otel:otel@tcp(mysql:3306)/otel?charset=utf8mb4&parseTime=True&loc=Local"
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

## 注意事项

1. **架构支持**: 默认构建 `amd64` 架构，如需其他架构（如 `arm64`），设置 `GOARCH` 环境变量：
   ```bash
   GOARCH=arm64 make docker-otelcontribcol
   ```

2. **镜像大小**: 使用 `scratch` 基础镜像，镜像非常小（通常 < 50MB）

3. **证书**: Dockerfile 已包含 CA 证书，支持 TLS 连接

4. **用户权限**: 镜像以非 root 用户（UID 10001）运行，提高安全性

## 发布到 Docker Hub

如果需要发布镜像：

```bash
# 登录 Docker Hub
docker login

# 打标签
docker tag otelcontribcol:latest your-username/otelcontribcol:latest

# 推送
docker push your-username/otelcontribcol:latest
```
