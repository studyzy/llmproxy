# 快速开始指南

## 5 分钟快速部署

### 1️⃣ 准备配置文件

编辑 `config.yaml`,替换以下内容:

```yaml
server:
  listen: ":8080"
  read_timeout: 30s
  write_timeout: 30s
  idle_timeout: 60s
  max_header_bytes: 1048576

upstream:
  base_url: "https://api.openai.com"  # 替换为你的上游地址
  timeout: 60s
  key: "sk-your-real-api-key"         # 替换为真实的上游 API Key

security:
  proxy_key: "my-secure-proxy-key"    # 替换为自定义的代理 Key
```

### 2️⃣ 选择部署方式

#### 方式 A: 使用 Makefile (推荐)

```bash
# 安装依赖并编译
make install
make build

# 运行服务
make run
```

#### 方式 B: 使用 Go 命令

```bash
# 编译
go build -o bin/llmproxy ./cmd/llmproxy

# 运行
./bin/llmproxy
```

#### 方式 C: 使用 Docker

```bash
# 使用 Docker Compose (最简单)
docker-compose up -d

# 或使用 Makefile
make docker-build
make docker-run
```

### 3️⃣ 验证服务

```bash
# 检查健康状态
curl http://localhost:8080/healthz
# 响应: OK

# 测试代理功能
curl http://localhost:8080/v1/chat/completions \
  -H "Authorization: Bearer my-secure-proxy-key" \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-3.5-turbo",
    "messages": [{"role": "user", "content": "Say hello"}]
  }'
```

### 4️⃣ 客户端配置

修改客户端配置,使用代理服务:

```python
# Python 示例
from openai import OpenAI

client = OpenAI(
    base_url="http://localhost:8080/v1",  # 指向代理服务
    api_key="my-secure-proxy-key"         # 使用代理 Key
)

response = client.chat.completions.create(
    model="gpt-3.5-turbo",
    messages=[{"role": "user", "content": "Hello"}]
)
print(response.choices[0].message.content)
```

```javascript
// Node.js 示例
import OpenAI from 'openai';

const client = new OpenAI({
  baseURL: 'http://localhost:8080/v1',  // 指向代理服务
  apiKey: 'my-secure-proxy-key'         // 使用代理 Key
});

const response = await client.chat.completions.create({
  model: 'gpt-3.5-turbo',
  messages: [{ role: 'user', content: 'Hello' }]
});
console.log(response.choices[0].message.content);
```

## 常用命令

```bash
# 查看所有可用命令
make help

# 运行测试
make test

# 生成测试覆盖率报告
make test-coverage

# 代码检查
make check

# 查看项目信息
make info

# 清理编译文件
make clean
```

## 配置热加载

修改 `config.yaml` 后,服务会在 5 秒内自动重载配置,无需重启!

## 故障排查

### 问题: 服务无法启动

**解决方案**:
1. 检查端口 8080 是否被占用: `lsof -i :8080`
2. 验证配置文件语法: `cat config.yaml`
3. 查看启动日志获取详细错误信息

### 问题: 客户端鉴权失败

**解决方案**:
1. 确认 `Authorization` 头格式为 `Bearer <proxy_key>`
2. 检查 proxy_key 是否与 config.yaml 一致
3. 注意 Key 前后不要有空格

### 问题: 上游请求失败

**解决方案**:
1. 测试上游地址可访问性: `curl <upstream_base_url>`
2. 验证上游 API Key 有效性
3. 检查网络连接和防火墙设置

## 下一步

- 阅读完整文档: [USAGE.md](USAGE.md)
- 了解架构设计: [openspec/changes/add-llm-proxy/design.md](openspec/changes/add-llm-proxy/design.md)
- 生产环境部署建议:
  - 使用 HTTPS (配置 Nginx/Caddy 反向代理)
  - 配置日志轮转
  - 设置进程监控 (systemd/supervisor)
  - 定期备份配置文件
