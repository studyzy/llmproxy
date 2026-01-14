# LLM Proxy 使用说明

## 快速开始

### 1. 配置服务

编辑 `config.yaml` 配置文件:

```yaml
server:
  listen: ":8080"                    # 监听地址
  read_timeout: 30s                  # 读超时
  write_timeout: 30s                 # 写超时
  idle_timeout: 60s                  # 空闲超时
  max_header_bytes: 1048576          # 最大请求头字节数 (1MB)

upstream:
  base_url: "https://api.openai.com" # 上游服务地址
  timeout: 60s                       # 请求超时
  key: "sk-your-upstream-api-key"    # 上游 API Key(替换为真实 Key)

security:
  proxy_key: "your-proxy-key"        # 代理鉴权 Key(替换为自定义 Key)
```

### 2. 启动服务

使用默认配置文件 `./config.yaml`:
```bash
./bin/llmproxy
```

或指定配置文件路径:
```bash
./bin/llmproxy -config /path/to/config.yaml
```

### 3. 使用代理

客户端使用示例:

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-proxy-key" \
  -d '{
    "model": "gpt-3.5-turbo",
    "messages": [{"role": "user", "content": "Hello!"}]
  }'
```

流式请求示例:

```bash
curl http://localhost:8080/v1/chat/completions \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer your-proxy-key" \
  -d '{
    "model": "gpt-3.5-turbo",
    "messages": [{"role": "user", "content": "Hello!"}],
    "stream": true
  }'
```

### 4. 健康检查

```bash
curl http://localhost:8080/healthz
# 响应: OK
```

## 配置热加载

服务启动后,修改 `config.yaml` 文件,变更会在 5 秒内自动生效,无需重启服务。

如果新配置解析失败,服务会继续使用旧配置并记录错误日志。

## 编译与部署

### 使用 Makefile (推荐)

项目提供了 Makefile 简化常用操作:

```bash
# 查看所有可用命令
make help

# 编译项目
make build

# 运行测试
make test

# 运行测试并生成覆盖率报告
make test-coverage

# 代码格式化
make fmt

# 运行所有检查(格式化、测试、vet)
make check

# 启动服务
make run

# 清理编译文件
make clean
```

### 从源码编译

```bash
# 初始化依赖
go mod tidy

# 运行测试
go test ./...

# 编译可执行文件
go build -o bin/llmproxy ./cmd/llmproxy
```

### Docker 部署

**使用 Makefile (推荐)**:

```bash
# 构建镜像
make docker-build

# 运行容器
make docker-run
```

**使用 Docker 命令**:

```bash
# 构建镜像
docker build -t llmproxy .

# 运行容器(挂载配置文件)
docker run -d \
  --name llmproxy \
  -p 8080:8080 \
  -v $(pwd)/config.yaml:/app/config.yaml:ro \
  llmproxy
```

**使用 Docker Compose**:

```bash
# 启动服务
docker-compose up -d

# 查看日志
docker-compose logs -f

# 停止服务
docker-compose down
```

## 注意事项

1. **安全性**: 
   - 请妥善保管 `proxy_key` 和上游 `key`
   - 建议使用环境变量或密钥管理系统存储敏感信息

2. **路径限制**: 
   - 代理仅转发 `/v1/*` 路径的请求
   - 其他路径会返回 400 错误

3. **日志脱敏**: 
   - 所有日志中的 Authorization 头已自动脱敏
   - 不会记录任何敏感密钥信息

4. **流式支持**: 
   - 代理完全支持 SSE 流式响应
   - FlushInterval 设置为 100ms,确保低延迟

## 故障排查

### 服务无法启动

- 检查配置文件路径是否正确
- 验证配置文件格式是否正确
- 确认监听端口未被占用

### 客户端鉴权失败

- 确认 `Authorization` 头格式为 `Bearer <proxy_key>`
- 检查 `proxy_key` 是否与配置文件一致

### 上游请求失败

- 验证上游 `base_url` 是否可访问
- 检查上游 `key` 是否有效
- 查看日志中的错误信息
