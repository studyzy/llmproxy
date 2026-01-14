## 1. 提案与对齐
- [x] 1.1 明确上游 base_url（真实 LLM 的 OpenAI 兼容地址）与需要透传的具体路径集合
- [x] 1.2 明确部署环境与网络约束（端口、TLS 终止位置、是否经由反向代理）

## 2. 实施（Go）
- [x] 2.1 初始化 Go module 与基础目录结构（例如 `cmd/llmproxy`）
- [x] 2.2 实现鉴权中间件：校验 `Authorization: Bearer <proxy_key>`
- [x] 2.3 实现反向代理：转发 `/v1/*` 请求到 `UPSTREAM_BASE_URL`
- [x] 2.4 注入上游鉴权：覆盖转发请求的 `Authorization` 为上游真实 Key
- [x] 2.5 流式透传：确保 SSE 响应能够及时 flush（并编写最小集成测试验证）
- [x] 2.6 健康检查：`GET /healthz` 返回 200
- [x] 2.7 日志与脱敏：记录请求方法/路径/耗时/状态码，禁止记录任何 Authorization 内容
- [x] 2.8 配置：使用 YAML 配置文件（监听地址、上游 base_url、proxy_key、上游 key、超时），支持 `-config` 指定路径并提供默认路径
- [x] 2.9 配置热加载：配置文件更新后无需重启即可对新请求生效，解析失败保留旧配置

## 3. 测试与验证
- [x] 3.1 单元测试：鉴权、header 注入、路径约束
- [x] 3.2 集成测试：使用 `httptest` 模拟上游，验证非流式与流式透传
- [x] 3.3 工具检查：`gofmt`、`goimports`、`go test ./...`、`go vet ./...`

## 4. 交付
- [x] 4.1 提供运行示例（仅命令示例即可，不额外新增 README，除非用户要求）
- [x] 4.2 可选：提供 Dockerfile（如用户需要）
