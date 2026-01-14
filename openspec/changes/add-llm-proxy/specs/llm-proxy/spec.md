## 新增需求

### 需求：OpenAI 兼容转发

系统必须提供一个 HTTP Proxy 服务，对外暴露 OpenAI 兼容 API，并将请求转发到配置的上游 OpenAI 兼容服务。

#### 场景：转发 /v1 路径请求
- **当** 客户端请求路径前缀为 `/v1/` 的任意 HTTP 请求到 Proxy
- **并且** 请求包含 `Authorization: Bearer <proxy_key>` 且校验通过
- **那么** Proxy 必须将该请求按原方法、路径、查询参数、请求体转发到 `UPSTREAM_BASE_URL`
- **并且** Proxy 必须覆盖转发请求的 `Authorization` 为 `Bearer <upstream_key>`
- **并且** Proxy 必须将上游响应的状态码、响应头、响应体原样返回给客户端

#### 场景：拒绝非 /v1 路径请求
- **当** 客户端请求路径不以 `/v1/` 开头
- **那么** Proxy 必须返回 404

### 需求：客户端鉴权（Proxy Key）

系统必须使用一个由配置文件配置的 Proxy Key 校验客户端请求。

#### 场景：鉴权失败
- **当** 客户端未提供 `Authorization` 头，或 `Authorization` 不满足 `Bearer <proxy_key>`
- **那么** Proxy 必须返回 401

#### 场景：鉴权成功
- **当** 客户端提供 `Authorization: Bearer <proxy_key>` 且与配置值一致
- **那么** Proxy 必须允许该请求继续转发

### 需求：流式响应透传（SSE）

系统必须支持 OpenAI 兼容的流式响应透传，确保客户端能够及时收到分片数据。

#### 场景：上游返回 SSE 流
- **当** 客户端发起会触发流式响应的请求（例如请求体中包含 `stream=true`）
- **并且** 上游响应的 `Content-Type` 为 `text/event-stream`（或其他上游流式类型）
- **那么** Proxy 必须以流式方式将上游响应写入客户端连接
- **并且** Proxy 必须避免对响应体进行聚合缓冲，确保低延迟 flush

### 需求：健康检查

系统必须提供健康检查端点用于运维探活。

#### 场景：健康检查成功
- **当** 客户端 `GET /healthz`
- **那么** Proxy 必须返回 200

### 需求：日志脱敏

系统必须避免在日志中泄露任何鉴权密钥。

#### 场景：记录请求日志
- **当** Proxy 记录请求相关日志
- **那么** 日志中禁止包含任何 `Authorization` 头的完整内容（包括 proxy_key 与 upstream_key）
