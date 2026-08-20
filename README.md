# go-api

一个只负责 ASR 和 TTS 的 Go AI 网关（从 NewAPI 核心能力中拆分）。

## 功能

- 仅代理以下两个接口：
  - `POST /v1/audio/transcriptions`（ASR）
  - `POST /v1/audio/speech`（TTS）
- 其他路径会返回 `404`
- 非 `POST` 请求返回 `405`

## 配置

通过环境变量配置：

- `NEWAPI_BASE_URL`：上游 NewAPI 地址（必填）
- `NEWAPI_API_KEY`：上游 NewAPI API Key（必填）
- `PORT`：网关监听端口（可选，默认 `8080`）

## 运行

```bash
go run ./cmd/gateway
```
