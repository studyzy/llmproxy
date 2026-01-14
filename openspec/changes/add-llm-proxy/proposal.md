# 变更：新增 LLM API 代理服务（OpenAI 兼容）

## 为什么

当前客户端需要直接持有并调用真实 LLM Provider 的 API Key，存在以下问题：
- Key 分发到多个应用/环境，泄露面扩大
- 真实 Key 一旦泄露，需要全量更换并同步更新所有客户端

通过在自有服务器部署一个 Go 实现的 Proxy：
- 客户端只持有“Proxy Key”（可控、可轮换）
- 服务端使用真实上游 Key 转发请求
- 对外保持 OpenAI 兼容接口，降低客户端改造成本

## 变更内容

- 新增一个可部署的 Go 单二进制服务，对外提供 OpenAI 兼容 HTTP API
- 使用 `Authorization: Bearer <proxy_key>` 校验客户端身份
- 转发请求到真实上游（OpenAI 兼容），并将上游真实 Key 注入到转发请求的 `Authorization` 头中
- 必须支持流式响应（SSE / `stream=true`）的透明透传
- 增加基础可运维能力：健康检查、结构化日志、超时配置、敏感信息脱敏
- 服务配置通过 YAML 配置文件提供，启动时读取配置文件启动 Proxy，并支持配置热加载

## 影响

- 受影响规范：新增 `llm-proxy`
- 受影响代码：新增 Go 服务代码（当前仓库暂无实现代码）
