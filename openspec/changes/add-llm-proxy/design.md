## 上下文

本变更需要实现一个面向客户端的 OpenAI 兼容 Proxy：
- 客户端调用 Proxy（使用 Proxy Key）
- Proxy 转发到真实上游（使用真实上游 Key）
- 要求支持流式 SSE 透传

## 目标 / 非目标

### 目标
- 对外提供 OpenAI 兼容的 HTTP API（至少覆盖客户端实际使用的 `/v1/*` 路径），默认按“透明代理”方式转发
- 鉴权：仅接受 `Authorization: Bearer <proxy_key>`（与配置文件中的 `proxy_key` 一致）
- 上游鉴权：转发请求时注入 `Authorization: Bearer <upstream_key>`，且不得在日志/响应中泄露上游 Key
- 流式：当客户端请求启用流式（例如 body 中 `stream=true`）时，服务端必须低延迟向下游刷新（flush）数据
- 运维：健康检查、可配置超时、基本请求日志（脱敏）
- 配置：使用 YAML 配置文件提供服务监听地址、上游 base_url、proxy_key、上游 key、超时等，并支持热加载

### 非目标
- 复杂的多租户/配额计费系统
- 规避上游风控或任何恶意用途
- 对上游进行并发“放大”或压测

## 决策

### 对外 API 形式
- 选择：OpenAI 兼容（透明代理）
- 理由：客户端改造最小；与大多数 SDK 兼容

### 转发实现方式
候选方案：
1) `net/http/httputil.ReverseProxy`
2) 手写 `http.Client` 转发（逐个复制 request/response）

选择：优先使用 `ReverseProxy`
- 理由：实现更小；天然支持大多数 HTTP 细节（headers、query、body）
- 注意：需要确认/配置缓冲与刷新行为（例如 `FlushInterval`），确保 SSE 流式不会被聚合缓冲

### 安全与脱敏
- 请求日志中禁止打印以下内容：
  - 客户端 `Authorization`（proxy_key）
  - 上游 `Authorization`（upstream_key）
- 响应转发时不得“改写”响应体以免破坏流式协议；仅透传状态码、header、body

## 风险 / 权衡

- 流式透传在不同上游与中间代理（Nginx/负载均衡）组合下可能被缓冲：需要明确 `Content-Type: text/event-stream` 透传，且在服务端侧启用 flush
- 透明代理意味着也会转发客户端可能发出的未知路径/方法：需要做基本的路径约束（建议限定在 `/v1/` 前缀），并保留可配置开关

## 迁移计划

- 第一步仅替换客户端 Base URL 指向 Proxy，同时将真实上游 Key 替换为 Proxy Key
- 若线上出现问题，可将客户端 Base URL 切回真实上游，回滚成本低

## 配置加载与热加载

### 配置文件格式
- 选择：YAML
- 启动参数：支持 `-config <path>` 指定配置文件路径
- 默认路径：当未指定 `-config` 时，使用默认配置路径 `./config.yaml`

### 配置热加载
- 目标：配置文件变更后无需重启即可生效
- 生效范围：对新进入的请求生效；正在处理中的请求继续按原连接与上下文完成
- 失败策略：若新配置解析/校验失败，继续沿用上一份有效配置，并记录错误日志（脱敏）

实现建议（非强制）：优先使用轮询检测文件变更时间（最小实现），必要时再引入文件监听依赖。

## 待决问题

- 默认配置文件路径固定为 `./config.yaml`
- 是否需要支持多 Proxy Key（本提案默认单 key，后续可扩展）
