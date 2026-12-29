# production-api-worker API Contract

> 版本：v1.0.94 ｜ 基準日期：2026-07-21 ｜ 適用範圍：local memory mode、Postgres + OTLP mode、OpenAPI contract、API contract scope coverage、Readiness lifecycle contract、Request decoding contract、Idempotency key contract、API latency metrics contract、Service transaction boundary contract、Panic recovery contract、Request correlation contract、API security contract、Rate limit contract、Shutdown signal contract、Trace shutdown contract、Trusted proxy client IP contract、CORS allowlist contract、Request body limit contract、HTTP server timeout contract、Startup configuration contract gate、Worker failure contract、Worker shutdown contract、Retry cancellation contract、Queue backpressure contract、DB pool contract gate、Migration Operation Contract、Prometheus config contract gate、Operational observability contract gate、Operational runbook scope freshness contract gate、Alertmanager routing governance contract gate、SLO incident response governance contract gate、Structured log schema governance contract gate、OTLP collector contract、OTLP export governance contract gate、Secret handling governance contract gate、Supply chain artifact governance contract gate、Platform promotion policy contract gate、Deployment controller config contract gate、CI quality gate contract、CI contract parity gate、Contract gate inventory、Docs publishing contract gate、Production workflow contract gate、Syntax flow SVG contract gate、Go ReleaseNote contract gate、Go ReleaseNote freshness evidence、Release version consistency contract gate、Release artifact chain contract gate、Release artifact metadata consistency contract gate、Release artifact continuity index contract gate、Release publish reconciliation contract gate、Dependency governance contract gate、Dependency audit evidence freshness contract gate、API edge security policy governance contract gate、Performance benchmark governance contract、Release rollback drill contract、Docker build contract、Compose runtime env contract、Compose smoke contract

這份文件固定 `production-api-worker` 對外可見的 HTTP 合約。內部 service、repository、queue、lifecycle、panic recovery、retry 或 observability 可以重構，但下列 endpoint、status code、JSON shape、錯誤 code、request correlation header、readiness 與 cancellation 行為需要透過 contract test 保護。

Machine-readable contract 位於 `production-api-worker/api/openapi.yaml`。此 YAML 需與本文件及 Go contract tests 一起維護，用於前端 mock、SDK 產生、API gateway review 或 contract diff。

API contract scope coverage 由 `node scripts/check-openapi-contract.mjs` 固定。新增或調整 release gate 時，除了更新表格與 OpenAPI description，也必須同步本文件首段適用範圍，避免 API contract header 漏列 Docs publishing、release artifact chain 或其他發布面 contract。

## Compatibility Rules

| 規則 | 說明 |
|---|---|
| 向後相容新增 | 可新增 response 欄位，但不得移除或改名既有欄位 |
| Request decoding | `POST /jobs` 只接受單一 JSON object；malformed JSON、unknown field、trailing JSON value 與空白 `name` 都必須回 `400 invalid_input` |
| Request decoding gate | `node scripts/check-request-decoding-contract.mjs` 必須固定 `DisallowUnknownFields`、單一 JSON value 檢查、`TestRequestDecodingContract`、OpenAPI、README、章節、Makefile 與 CI 入口 |
| Idempotency key contract | `POST /jobs` 可帶 `Idempotency-Key`；命中已提交的同一 key 時回原 job、不再入列；PostgreSQL 併發首次提交另有競爭限制 |
| Idempotency key gate | `node scripts/check-idempotency-key-contract.mjs` 必須固定 header、validation、memory/Postgres repository、migration unique index、`TestIdempotencyKeyContract`、`TestCreateJobIdempotencyKeyContract`、OpenAPI、README、章節、Makefile 與 CI 入口 |
| API latency metrics contract | `api_request_duration_seconds` 必須以 `route`、`method`、`status` labels 輸出 HTTP latency histogram；`status` 取實際首個最終回應狀態（包含隱含 200），不因後續 WriteHeader 或暫時性 1xx 而改寫（101 為切換協定的最終狀態）。 |
| API latency metrics gate | `node scripts/check-api-latency-metrics-contract.mjs` 必須固定 runtime histogram、metrics middleware、`TestAPILatencyMetricsContract`、README、章節、Makefile 與 CI 入口 |
| Service transaction boundary contract | `CreateJob` 必須使用 `sql.TxOptions{Isolation: sql.LevelReadCommitted}` 建立 job，commit 後才 enqueue，queue 滿載時需以 transaction 回寫 `failed` |
| Service transaction boundary gate | `node scripts/check-service-transaction-boundary-contract.mjs` 必須固定 `TestServiceTransactionBoundaryContract`、service 實作、README、章節、Makefile 與 CI 入口 |
| Request body limit | `POST /jobs` request body 超過 `REQUEST_BODY_LIMIT_BYTES` 時必須回 `413 payload_too_large`，不可繼續 decode 或排入 queue |
| HTTP server timeout | `HTTP_READ_HEADER_TIMEOUT`、`HTTP_READ_TIMEOUT`、`HTTP_WRITE_TIMEOUT`、`HTTP_IDLE_TIMEOUT`、`HTTP_SHUTDOWN_TIMEOUT`、`QUEUE_DRAIN_TIMEOUT` 必須集中設定並 fail fast |
| Worker failure contract | worker processor 回錯時仍需記錄 duration，並把結果標記為 `failed`；成功路徑需標記 `success`，避免 queue failure 只存在於 log |
| Worker shutdown contract | `Queue.Enqueue` 與 `Queue.ShutdownContext` 必須共用 mutex 保護 `closed` 狀態、channel send 與 close；shutdown 後新 enqueue 回 `worker.ErrClosed` |
| Worker shutdown gate | `node scripts/check-worker-shutdown-contract.mjs` 必須固定 `ErrClosed`、`TestEnqueueAfterShutdownReturnsClosedError`、`TestConcurrentEnqueueAndShutdownDoesNotPanic`、Makefile、README、章節與 CI 入口 |
| 錯誤分支 | client 應依 `error.code` 判斷，不依自然語言 message |
| Status enum | `pending`、`processing`、`done`、`failed` 是穩定字串 |
| Request correlation | server 必須回傳 `X-Request-ID`；client 提供時需原樣保留 |
| Request correlation gate | `node scripts/check-request-correlation-contract.mjs` 必須固定 `X-Request-ID`、request context、structured log、trace attribute、OpenAPI 與 CI 入口 |
| Structured log schema governance gate | `node scripts/check-structured-log-schema-governance-contract.mjs` 必須固定 structured log schema governance contract gate、log redaction policy、log retention owner 與 audit log review cadence |
| Readiness lifecycle | draining 時 `/readyz` 必須回 `503`，讓外部導流系統停止送新 request |
| Readiness lifecycle gate | `node scripts/check-readiness-contract.mjs` 必須固定 `/livez=200`、`/readyz=200/503`、public probes、Go tests、OpenAPI、README、章節、Makefile 與 CI 入口 |
| Panic recovery | 未預期 panic 必須回 `500` 與穩定 `internal_error` JSON，不暴露 panic 細節 |
| Panic recovery gate | `node scripts/check-panic-recovery-contract.mjs` 必須固定 `recoverMiddleware`、`TestPanicRecoveryContract`、OpenAPI、README、章節、Makefile 與 CI 入口 |
| Request timeout | handler deadline exceeded 必須回 `504 request_timeout`，不得漂移成 `500 internal_error` |
| Request timeout gate | `node scripts/check-request-timeout-contract.mjs` 必須固定 `contextWithTimeout`、`context.DeadlineExceeded`、`TestRequestTimeoutContract`、OpenAPI、README、章節、Makefile 與 CI 入口 |
| Startup configuration | `PORT`、`QUEUE_SIZE`、`WORKERS` 與 DB pool 設定必須先驗證；錯誤設定 fail fast，不可 silent fallback |
| Startup configuration contract gate | `node scripts/check-startup-config-contract.mjs` 必須固定 `PORT`、`QUEUE_SIZE`、`WORKERS`、`OTEL_EXPORTER_OTLP_ENDPOINT`、config loader、Go tests、README、章節、Makefile 與 CI 入口 |
| DB pool contract gate | `node scripts/check-db-pool-contract.mjs` 必須固定 DB pool env、config default / override / fail-fast、repository pool 套用、`api-worker` wiring、文件、Makefile 與 CI 入口 |
| API security | `API_KEY` 有值時，`/jobs` 與 `/metrics` 必須要求 Bearer token；health endpoint 仍需公開供部署系統探測 |
| API security gate | `node scripts/check-api-security-contract.mjs` 必須固定 `API_KEY`、Bearer auth、公開 health probes、安全標頭、Go tests、OpenAPI 與 CI 入口 |
| API edge security policy governance contract gate | `node scripts/check-api-edge-security-policy-contract.mjs` 必須固定 gateway owner、API Gateway / WAF policy、OAuth2 / OIDC issuer、mTLS boundary、TLS termination owner、trusted header forwarding、identity propagation 與 evidence retention |
| SLO incident response governance contract gate | `node scripts/check-slo-incident-response-governance-contract.mjs` 必須固定 availability SLO、error budget policy、incident commander、escalation policy、mitigation decision、customer impact note 與 postmortem action owner |
| Structured log schema governance contract gate | `node scripts/check-structured-log-schema-governance-contract.mjs` 必須固定 `request_id`、`trace_id`、`severity`、`error_code`、`route`、log redaction policy、log retention owner 與 audit log review cadence |
| Secret handling governance contract gate | `node scripts/check-secret-handling-governance-contract.mjs` 必須固定 `API_KEY`、`PPROF_TOKEN`、bearer token file、secret mount、secret rotation owner、no hard-coded production credentials 與 incident artifact redaction |
| Supply chain artifact governance contract gate | `node scripts/check-supply-chain-artifact-governance-contract.mjs` 必須固定 SBOM、image signing、provenance / attestation、artifact retention、promotion approval 與 release evidence owner |
| Platform promotion policy contract gate | `node scripts/check-platform-promotion-policy-contract.mjs` 必須固定 platform promotion policy、environment approval、progressive rollout、platform-native signing、artifact verification 與 rollback owner |
| Deployment controller config contract gate | `node scripts/check-deployment-controller-config-contract.mjs` 必須固定 deployment controller、cloud environment template、environment manifest、progressive rollout controller、health gate、rollback trigger 與 promotion evidence |
| Security headers | 所有 response 應回 `X-Content-Type-Options`、`X-Frame-Options` 與 `Referrer-Policy` |
| CORS allowlist | 預設不回 CORS header；只有 `CORS_ALLOWED_ORIGINS` 明確列入的 exact origin 才回 `Access-Control-Allow-Origin` |
| Rate limit | `/jobs` 與 `/jobs/{id}` 需有 per-client IP 限速；超限回 `429 rate_limited`，health endpoint 不限速 |
| Trusted proxy | 只有 `RemoteAddr` 落在 `TRUSTED_PROXY_CIDRS` 時才採用 `X-Forwarded-For` 第一個 IP；未信任來源不可用 header 偽造 client IP |
| Trusted proxy client IP contract gate | `node scripts/check-trusted-proxy-contract.mjs` 必須固定 `TRUSTED_PROXY_CIDRS`、`X-Forwarded-For` 第一個 IP、untrusted `RemoteAddr` fallback、Go test、runbook、Makefile 與 CI 入口 |
| Shutdown signal | `api-worker` 必須同時監聽 SIGINT 與 SIGTERM，讓 local Ctrl+C、Docker stop 與 Kubernetes rolling deploy 都進入 draining |
| Trace shutdown contract | trace provider shutdown 必須使用 3 秒 bounded context，`api-worker` process exit 需呼叫 `obs.Shutdown(context.Background())` |
| Trace shutdown gate | `node scripts/check-trace-shutdown-contract.mjs` 必須固定 `TestTraceShutdownContract`、observability shutdown deadline、api-worker exit hook、README、章節、Makefile 與 CI 入口 |
| Prometheus config contract gate | `node scripts/check-prometheus-config-contract.mjs` 必須固定 scrape config、rule_files、alert rules、Compose monitoring profile、API key scrape auth 風險、Makefile 與 CI 入口 |
| Operational observability contract gate | `node scripts/check-operational-observability-contract.mjs` 必須固定 runbook、Prometheus scrape config、alert rules、Compose monitoring profile、API key scrape auth 風險、Makefile 與 CI 入口 |
| Alertmanager routing governance contract gate | `node scripts/check-alertmanager-routing-contract.mjs` 必須固定 Alertmanager route、receiver owner、escalation owner、silence policy、notification evidence、Prometheus alerting target、Compose service、Makefile 與 CI 入口 |
| OTLP collector contract | `node scripts/check-otel-collector-contract.mjs` 必須固定 `production-api-worker/otel-collector.yaml`、OTLP gRPC receiver `0.0.0.0:4317`、`debug exporter`、Compose endpoint `OTEL_EXPORTER_OTLP_ENDPOINT=otel-collector:4317`、API contract scope、OpenAPI description、整合視覺課程、Makefile 與 CI 入口 |
| Operational runbook scope freshness contract gate | `node scripts/check-operational-runbook-scope-contract.mjs` 必須固定 runbook metadata、完整日期時間、API contract scope coverage、Docs publishing contract gate、Release artifact chain contract gate、Secret handling governance contract gate 與 Supply chain artifact governance contract gate |
| OTLP export governance contract gate | `node scripts/check-otel-export-governance-contract.mjs` 必須固定 local debug exporter、production backend owner、sampling rate、retention window、sensitive attribute redaction 與 trace data owner |
| Docs publishing contract gate | `node scripts/check-docs-publishing-contract.mjs` 必須固定 `docs/index.html`、`fix-docs-index-links.mjs --check`、`check-html-home-links.mjs`、GitHub Pages link fix、Makefile 與 CI 入口 |
| CI quality gate contract | `node scripts/check-ci-quality-gate-contract.mjs` 必須固定 root course、production contracts、`go mod verify`、`go test -race -cover`、`govulncheck ./...`、Docker build、Compose smoke、Makefile 與 CI 入口 |
| Contract gate inventory | `node scripts/check-contract-gate-inventory-contract.mjs` 必須固定 58 個 root contract checker 都被 GitHub Actions 呼叫，且 Makefile、README、API contract、章節與整合視覺課程入口一致 |
| Production workflow contract gate | `node scripts/check-production-workflow-contract.mjs` 必須固定 `production-api-worker/.github/workflows/production-api-worker.yml` 保留 `make ci-contract`、race/coverage、govulncheck、Docker build、Compose smoke、failure logs 與 cleanup |
| Syntax flow SVG contract gate | `node scripts/check-syntax-flow-svg-contract.mjs` 必須固定語法流程圖補充頁保留 25 個 flow、標準流程圖符號、SVG metadata、blueprint renderer、Makefile 與 CI 入口 |
| Go ReleaseNote contract gate | `node scripts/check-go-release-notes-contract.mjs` 必須固定 `scripts/generate-go-release-notes.mjs`、`ReleaseNote/`、`docs/ReleaseNote/`、Go 1.1-1.27 必要報告區塊、官方來源、支援狀態、Go 1.27.4 / Go 1.26.11 patch 訊號、Makefile 與 CI 入口 |
| Go ReleaseNote freshness evidence | `node scripts/check-go-release-notes-freshness-contract.mjs` 必須固定 official Go Release History verified 時間、Go 1.27.4 / Go 1.26.11 baseline、ReleaseNote index 來源證據、Makefile 與 CI 入口 |
| Release version consistency contract gate | `node scripts/check-release-version-consistency-contract.mjs` 必須固定 `VERSION`、`CHANGELOG.md`、README、API contract、OpenAPI、章節、整合視覺課程、`docs/index.html`、Makefile 與 CI 的目前版本一致性 |
| Release artifact chain contract gate | `node scripts/check-release-artifact-chain-contract.mjs` 必須固定同 timestamp 的審查報告、內容需要更新的部分、更新資料、VERSION、CHANGELOG、docs/index、Makefile 與 CI 入口 |
| Release artifact metadata consistency contract gate | `node scripts/check-release-artifact-metadata-contract.mjs` 必須固定同 timestamp 的審查報告、內容需要更新的部分與更新資料在版本、完整日期時間、本輪主題、來源引用與 artifact reference 上一致 |
| Release artifact continuity index contract gate | `node scripts/check-release-artifact-continuity-contract.mjs` 必須固定近期 release artifacts 的版本 sequence、timestamp 配對、三件套對應與 update record 自我引用 |
| Release publish reconciliation contract gate | `node scripts/check-release-publish-reconciliation-contract.mjs` 必須固定 remote release 已建立但 final release-record amend / tag 更新仍 local-only 時的 `HEAD`、`origin/main`、`tag^{}`、`force-with-lease`、recovery command，以及 blocked-push recovery 成功推送輸出與 Release publish recovery continuation |
| Dependency governance contract gate | `node scripts/check-dependency-governance-contract.mjs` 必須固定 root module 與 `production-api-worker` 的 `go mod verify`、`go list -m -u all`、`govulncheck ./...`、離線限制、Makefile 與 CI 入口 |
| Dependency audit evidence freshness contract gate | `node scripts/check-dependency-audit-evidence-contract.mjs` 必須固定 release evidence retention、root / production module dependency audit coverage，以及 module proxy / vulnerability database 離線時只能記錄為待補掃描 |
| Supply chain artifact governance contract gate | `node scripts/check-supply-chain-artifact-governance-contract.mjs` 必須固定 SBOM、image signing、provenance / attestation、artifact retention、promotion approval、release evidence owner、Makefile、CI、README、OpenAPI、章節與整合視覺課程入口 |
| Platform promotion policy contract gate | `node scripts/check-platform-promotion-policy-contract.mjs` 必須固定 platform promotion policy、environment approval、progressive rollout、platform-native signing、artifact verification、rollback owner、Makefile、CI、README、OpenAPI、runbook、章節與整合視覺課程入口 |
| Deployment controller config contract gate | `node scripts/check-deployment-controller-config-contract.mjs` 必須固定 deployment controller、cloud environment template、environment manifest、progressive rollout controller、health gate、rollback trigger、promotion evidence、Makefile、CI、README、OpenAPI、runbook、章節與整合視覺課程入口 |
| Performance benchmark governance contract | `node scripts/check-performance-benchmark-governance-contract.mjs` 必須固定 benchmark A/B、`benchstat old.txt new.txt`、pprof、metrics、Makefile、CI 與教材入口 |
| Release rollback drill contract | `node scripts/check-release-rollback-drill-contract.mjs` 必須固定 rollback decision、previous image restore、migration rollback boundary、health verification、metrics verification、postmortem evidence、Makefile 與 CI 入口 |
| Docker build contract | `node scripts/check-docker-build-contract.mjs` 必須固定 Dockerfile、`CGO_ENABLED=0`、`api-worker` / `migrate` binaries、`distroless/static-debian12` runtime image、`docker build -t production-api-worker:ci ./production-api-worker`、`docker build -t production-api-worker:standalone .`、Makefile 與 CI 入口 |
| Compose runtime env contract | `node scripts/check-compose-runtime-env-contract.mjs` 必須固定 `docker-compose.yml`、Postgres、migrate、api、OTEL collector、Prometheus `monitoring` profile、`DATABASE_URL`、`OTEL_EXPORTER_OTLP_ENDPOINT`、`API_KEY`、`REQUEST_BODY_LIMIT_BYTES`、`TRUSTED_PROXY_CIDRS`、`CORS_ALLOWED_ORIGINS`、service dependency、Makefile 與 CI 入口 |
| Compose smoke contract | `node scripts/check-compose-smoke-contract.mjs` 必須固定 `docker compose up -d --build`、host-side `scripts/compose-smoke.sh`、`/livez`、`/readyz`、`POST /jobs`、`GET /jobs/{id}`、`/metrics`、`docker compose logs --no-color`、Makefile 與 CI 入口 |
| OpenAPI sync | endpoint、request schema、response schema、error code、Bearer auth 與 `X-Request-ID` 需同步 `api/openapi.yaml` |
| Worker shutdown | queue close 與 enqueue send 必須同步，shutdown 後新 enqueue 回穩定錯誤，並由 `node scripts/check-worker-shutdown-contract.mjs` 固定 |
| Worker result metric | `TestWorkerFailureResultContract` 需固定 `worker_jobs_total{result="success"}` / `worker_jobs_total{result="failed"}` 的分類邊界 |
| Retry cancellation contract | deadlock retry 的 backoff 必須尊重 `context` cancellation / deadline，並由 `node scripts/check-retry-cancellation-contract.mjs` 固定文件、Go test、Makefile 與 CI 入口 |
| Breaking change | 需新增版本路由或遷移期，不能直接覆蓋既有合約 |
| Release gate | 任何 handler、service retry 或 queue lifecycle 改動都要跑 contract / cancellation / shutdown safety test |

## Request Correlation

所有 endpoint 都回傳 `X-Request-ID`：

- Client 提供 `X-Request-ID` 時，server 原樣回傳同一個值。
- Client 未提供時，server 產生 `req-*` 格式 ID。
- 同一個 ID 會放進 request context、structured log 欄位 `request_id` 與 trace attribute `request.id`。
- Release gate 需包含 `TestRequestIDContract`、`TestCreateJobContract` 與 `node scripts/check-request-correlation-contract.mjs`，避免 middleware 或 OpenAPI 重構時漏掉 request id。

```http
X-Request-ID: request-from-client
```

## Error Envelope

所有錯誤回應使用相同格式：

```json
{
  "error": {
    "code": "invalid_input",
    "message": "invalid input"
  }
}
```

```bash
node scripts/check-request-timeout-contract.mjs
cd production-api-worker && make request-timeout-check
```

| Code | HTTP status | 觸發條件 |
|---|---:|---|
| `invalid_input` | 400 | JSON 無法解析、unknown field、trailing JSON value、缺少/空白 `name` |
| `payload_too_large` | 413 | `POST /jobs` request body 超過 `REQUEST_BODY_LIMIT_BYTES` |
| `not_found` | 404 | 查詢不存在的 job |
| `queue_full` | 503 | bounded queue 無法接受新工作 |
| `request_timeout` | 504 | request context deadline exceeded |
| `rate_limited` | 429 | 同一 client IP 超過 `RATE_LIMIT_REQUESTS_PER_MINUTE` |
| `unauthorized` | 401 | `API_KEY` 已設定但缺少或送錯 `Authorization: Bearer <token>` |
| `internal_error` | 500 | 未分類的伺服器錯誤或 handler panic recovery |

## API Security

`API_KEY` 是最小安全合約，用於示範 production API 不應讓業務 endpoint 與 metrics endpoint 無條件公開。空值代表 local teaching mode；有值時受保護 endpoint 必須帶 Bearer token。

```http
Authorization: Bearer dev-secret
```

| Endpoint | 認證策略 |
|---|---|
| `POST /jobs` | `API_KEY` 有值時必須帶 Bearer token |
| `GET /jobs/{id}` | `API_KEY` 有值時必須帶 Bearer token |
| `GET /metrics` | `API_KEY` 有值時必須帶 Bearer token |
| `GET /livez` | 永遠公開 |
| `GET /readyz` | 永遠公開 |

所有 endpoint response 需保留：

```http
X-Content-Type-Options: nosniff
X-Frame-Options: DENY
Referrer-Policy: no-referrer
```

Release gate 需包含：

```bash
go test ./internal/api -run 'TestAPIKeyAuthContract|TestSecurityHeadersContract' -count=1
node scripts/check-api-security-contract.mjs
```

## POST /jobs

可選 header：

```http
Idempotency-Key: retry-demo-1
```

伺服器對解析後的 `Idempotency-Key` 值限制最多 128 bytes；建議使用無空白的 ASCII 不透明識別字串。OpenAPI 的 `maxLength: 128` 計算 Unicode 字元，不是位元組，因此只是必要上限，不能取代伺服器的位元組檢查。

第一個未命中既有 key 的有效請求會先提交 job，再嘗試排入 worker queue。有效請求若以同一個 `Idempotency-Key` 命中既有 job，回傳原 ID 與當前狀態，不新增資料列，也不重新排隊。Postgres mode 使用 `jobs.idempotency_key` 的 `idx_jobs_idempotency_key` unique index 保護 key 唯一性。

| 情境 | HTTP 與 job 狀態 | 是否再入列 |
| --- | --- | --- |
| 新 job 成功入列 | `202 Accepted`，新 job；回應為 `pending` | 是，首次入列 |
| 新 job 入列時佇列已滿 | `503 queue_full`；若失敗狀態成功寫回，原 job 為 `failed` | 否，這次入列被拒絕 |
| 同一 key 重送且命中前一列的 job | `202 Accepted`，原 ID 與當前狀態；若已成功寫回，仍為 `failed` | 否，即使佇列已恢復 |

重送時先讀取回應的 `id` 與 `status`，必要時用 `GET /jobs/{id}` 確認；不要僅憑 `202` 判定任務已重新排隊或執行成功。若失敗狀態未能寫回，資料列可能仍顯示 `pending`，也不能據此確認已入列。[RFC 9110 §15.3.3](https://www.rfc-editor.org/rfc/rfc9110.html#section-15.3.3) 說明 `202` 不保證處理完成；同 key 不重新入列是此專案的行為。

#### PostgreSQL：唯一索引不等於併發重送必定成功

已提交後再重送，和兩個同 key 請求同時第一次送達，是不同測試。範例在 `Read Committed` 交易中先查再新增：如果兩個交易都沒查到該 key，索引仍會阻止兩筆同 key 資料列同時提交。若其中一筆先提交，另一筆可能在新增時收到 `23505 unique_violation`。目前程式未把這種衝突轉成讀回既有 job；當錯誤傳到 HTTP handler，會回 `500 internal_error`。後續同 key 請求若查到已提交的 job，則走原本的重送路徑，不再入列。參考 PostgreSQL 16 的[交易隔離](https://www.postgresql.org/docs/16/transaction-iso.html#XACT-READ-COMMITTED)與[唯一性檢查](https://www.postgresql.org/docs/16/index-unique-checks.html)。

Memory store 會將交易序列化，既有測試不能證明 PostgreSQL 的併發行為。離線注入 `23505` 驗證的是錯誤映射，不是真資料庫競爭。若要把「兩個併發請求都回同一個 job」列為驗收條件，須在隔離的 PostgreSQL 環境驗證兩個回應、提交列數與入列次數；不能只驗證唯一索引存在。

相關測試：`TestIdempotencyKeyContract`、`TestIdempotencyKeyContractQueueFullReplay`、`TestCreateJobIdempotencyKeyContract`。靜態 gate：`node scripts/check-idempotency-key-contract.mjs`。

### Request

```http
POST /jobs
Content-Type: application/json
X-Request-ID: request-from-client
```

```json
{
  "name": "resize",
  "payload": "image"
}
```

| 欄位 | 型別 | 必填 | 限制 |
|---|---|---|---|
| `name` | string | 是 | 不可為空 |
| `payload` | string | 否 | 最大 4096 bytes |

`payload` 的 4096 bytes 上限是 JSON 解碼後字串的 UTF-8 位元組長度，不是字元數，也不是整個 HTTP body。例如 1365 個「溫」加 1 個 ASCII 字元剛好 4096 bytes；再加 1 個即超限。OpenAPI `maxLength: 4096` 計算 Unicode 字元，客戶端仍須另外檢查 UTF-8 位元組長度。參考 [JSON Schema Validation §6.3.1](https://json-schema.org/draft/2020-12/json-schema-validation#name-maxlength)。

Request body 必須是單一 JSON object；多個 JSON value、未知欄位或格式錯誤都視為 `invalid_input`。整體 body 大小由 `REQUEST_BODY_LIMIT_BYTES` 控制，超限時回 `413 payload_too_large`。

### Success Response

```http
202 Accepted
Content-Type: application/json
X-Request-ID: request-from-client
```

```json
{
  "id": "job-1",
  "name": "resize",
  "payload": "image",
  "status": "pending",
  "attempts": 0,
  "created_at": "2026-05-13T06:03:49Z",
  "updated_at": "2026-05-13T06:03:49Z"
}
```

首次新增的回應使用同一筆交易內讀回的資料列（包含實際儲存的 `created_at` 與 `updated_at`），交易提交後才嘗試入列；若讀回失敗，交易回滾且不入列。未經 worker 更新時，這兩個時間戳與查詢、同 key 重送的結果一致；任務狀態後續變化時，`updated_at` 可能更新。

## GET /jobs/{id}

查詢 job 目前狀態。

### Success Response

```http
200 OK
Content-Type: application/json
```

Response schema 與 `POST /jobs` 成功回應相同。

### Not Found

```http
404 Not Found
Content-Type: application/json
```

```json
{
  "error": {
    "code": "not_found",
    "message": "not found"
  }
}
```

## Health and Metrics

| Endpoint | Status | 用途 |
|---|---:|---|
| `GET /livez` | 200 | process 存活檢查 |
| `GET /readyz` | 200 | readiness 檢查，可接新 request |
| `GET /readyz` | 503 | draining，停止接新流量並等待既有工作收斂 |
| `GET /metrics` | 200 | Prometheus metrics |

Readiness lifecycle gate 需包含：

```bash
go test ./internal/api -run 'TestReadinessContract' -count=1
go test ./internal/lifecycle -run 'TestReadinessSwitchesToDraining' -count=1
node scripts/check-readiness-contract.mjs
```

## Startup Configuration

`api-worker` 啟動前會先驗證環境變數。這些設定雖然不是 HTTP response schema，但會直接影響操作合約、容量規劃與 incident 排查。

| Env | 預設值 | 驗證 |
|---|---:|---|
| `PORT` | `8080` | TCP port `1-65535` |
| `QUEUE_SIZE` | `64` | 正整數 |
| `WORKERS` | `4` | 正整數 |
| `DATABASE_URL` | 空字串 | 空字串時使用 memory store |
| `DATABASE_MAX_OPEN_CONNS` | `25` | 正整數 |
| `DATABASE_MAX_IDLE_CONNS` | `10` | 正整數，且不可大於 `DATABASE_MAX_OPEN_CONNS` |
| `DATABASE_CONN_MAX_LIFETIME` | `30m0s` | 正數 duration，例如 `30m` 或 `1h` |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | 空字串 | 空字串時使用 stdout trace exporter |
| `API_KEY` | 空字串 | 空值停用 API key；有值時保護 `/jobs` 與 `/metrics` |
| `CORS_ALLOWED_ORIGINS` | 空字串 | comma-separated exact `http` / `https` origins；不可使用 wildcard、path、query 或 fragment |
| `REQUEST_BODY_LIMIT_BYTES` | `1048576` | 正整數 byte 數；限制 `POST /jobs` body |
| `HTTP_READ_HEADER_TIMEOUT` | `3s` | 正數 duration；限制讀取 request headers 的時間 |
| `HTTP_READ_TIMEOUT` | `5s` | 正數 duration；限制讀取完整 request 的時間 |
| `HTTP_WRITE_TIMEOUT` | `10s` | 正數 duration；限制 response 寫出時間 |
| `HTTP_IDLE_TIMEOUT` | `60s` | 正數 duration；限制 keep-alive idle connection |
| `HTTP_SHUTDOWN_TIMEOUT` | `5s` | 正數 duration；限制 HTTP server graceful shutdown 等待時間 |
| `QUEUE_DRAIN_TIMEOUT` | `10s` | 正數 duration；限制 worker queue drain 等待時間 |
| `RATE_LIMIT_REQUESTS_PER_MINUTE` | `120` | 正整數；每個 client IP 每分鐘業務 endpoint 呼叫上限 |
| `TRUSTED_PROXY_CIDRS` | 空字串 | comma-separated CIDR；空值時不信任 `X-Forwarded-For` |

錯誤設定必須讓 process fail fast，例如 `PORT=http`、`QUEUE_SIZE=0`、`WORKERS=-1`、`DATABASE_MAX_IDLE_CONNS > DATABASE_MAX_OPEN_CONNS`、`DATABASE_CONN_MAX_LIFETIME=soon`、`RATE_LIMIT_REQUESTS_PER_MINUTE=0`、`REQUEST_BODY_LIMIT_BYTES=0`、`HTTP_READ_TIMEOUT=0s`、`QUEUE_DRAIN_TIMEOUT=-5s`、`TRUSTED_PROXY_CIDRS=not-a-cidr` 或 `CORS_ALLOWED_ORIGINS=https://app.example.com/path` 不應被靜默改成預設值。

DB pool contract gate 需確認 `OpenPostgresWithPool` 將 `DATABASE_MAX_OPEN_CONNS`、`DATABASE_MAX_IDLE_CONNS`、`DATABASE_CONN_MAX_LIFETIME` 套用到 `sql.DB`，且 `api-worker` 從 config 傳遞 pool 設定到 repository：

```bash
node scripts/check-db-pool-contract.mjs
cd production-api-worker && make db-pool-check
```

## HTTP Server Timeout

HTTP timeout 是 server 操作合約，不是單純效能參數。`api-worker` 必須同時設定 request header、request body、response write、keep-alive idle、shutdown 與 queue drain timeout，避免 slow client、卡住的 response 或過長 drain 讓 rolling deploy 無法預測。

```bash
HTTP_READ_HEADER_TIMEOUT=3s \
HTTP_READ_TIMEOUT=5s \
HTTP_WRITE_TIMEOUT=10s \
HTTP_IDLE_TIMEOUT=60s \
HTTP_SHUTDOWN_TIMEOUT=5s \
QUEUE_DRAIN_TIMEOUT=10s \
go run ./cmd/api-worker
```

| 項目 | 合約 |
|---|---|
| Slow header | `HTTP_READ_HEADER_TIMEOUT` 套用到 `http.Server.ReadHeaderTimeout` |
| Slow body | `HTTP_READ_TIMEOUT` 套用到 `http.Server.ReadTimeout`，並和 `REQUEST_BODY_LIMIT_BYTES` 一起保護輸入邊界 |
| Slow response | `HTTP_WRITE_TIMEOUT` 套用到 `http.Server.WriteTimeout` |
| Keep-alive | `HTTP_IDLE_TIMEOUT` 套用到 `http.Server.IdleTimeout` |
| Shutdown | `HTTP_SHUTDOWN_TIMEOUT` 控制 `server.Shutdown` 最大等待時間 |
| Queue drain | `QUEUE_DRAIN_TIMEOUT` 控制 worker queue drain 最大等待時間 |
| Test gate | `go test ./cmd/api-worker -run 'TestHTTPServerTimeoutContract' -count=1` |

## Request Body Limit

Request body limit 是 HTTP 邊界保護，不是 domain validation。`POST /jobs` 會先用 `http.MaxBytesReader` 限制 body，再交給 JSON decoder；超過 `REQUEST_BODY_LIMIT_BYTES` 時，服務必須回 `413 payload_too_large`，並保留 `X-Request-ID` 方便排障。

```http
413 Request Entity Too Large
Content-Type: application/json
X-Request-ID: request-from-client
```

```json
{
  "error": {
    "code": "payload_too_large",
    "message": "payload too large"
  }
}
```

| 項目 | 合約 |
|---|---|
| 設定 | `REQUEST_BODY_LIMIT_BYTES`，預設 `1048576` |
| Protected routes | `POST /jobs` |
| Error code | `payload_too_large` |
| Test gate | `go test ./internal/api -run 'TestRequestBodyLimitContract' -count=1` |

## CORS Allowlist

CORS 是瀏覽器同源政策的瀏覽器端合約，不是 API 認證。`production-api-worker` 預設不回 `Access-Control-Allow-Origin`，避免教學範例被誤解成可對任意網站開放。只有明確設定 `CORS_ALLOWED_ORIGINS` 時，server 才會對符合 allowlist 的 exact origin 回 CORS headers。

```bash
CORS_ALLOWED_ORIGINS=https://app.example.com,http://localhost:5173 go run ./cmd/api-worker
```

| 項目 | 合約 |
|---|---|
| 設定 | `CORS_ALLOWED_ORIGINS`，預設空值 |
| Origin 格式 | exact `http` / `https` origin，例如 `https://app.example.com` 或 `http://localhost:5173` |
| 禁止格式 | wildcard `*`、path、query、fragment、`file://` |
| Allowed preflight | `OPTIONS` 回 `204`、`Access-Control-Allow-Origin`、`Access-Control-Allow-Methods`、`Access-Control-Allow-Headers`、`Vary: Origin` |
| Allowed request headers | `Authorization`、`Content-Type`、`X-Request-ID`、`Idempotency-Key`；明確列入來源的瀏覽器可使用同 key 重送 `POST /jobs`，不使用 wildcard，也不取代 API 認證。 |
| Blocked preflight | 未列入 allowlist 的 origin 回 `403`，且不回 `Access-Control-Allow-Origin` |
| Test gate | `go test ./internal/api -run 'TestCORSAllowedOriginsContract' -count=1` |

正式部署仍應讓 API Gateway、Ingress 或 WAF 管理外部 TLS、認證與跨域政策；此合約只固定 Go service 在需要被瀏覽器前端呼叫時的最小安全邊界。

## CI Contract Parity Gate

`make ci-contract` 是本機 release 前最常跑的 production contract bundle，因此它必須和 GitHub Actions `production-contract` job 使用相同的 API contract test selector。此 gate 固定 `TestCORSAllowedOriginsContract` 不可只存在於 CI workflow 或單獨 `make cors-check`，避免本機驗證漏掉瀏覽器跨域安全邊界。

| 項目 | 合約 |
|---|---|
| Makefile gate | `make ci-contract` 的 `./internal/api` selector 必須包含 `TestCORSAllowedOriginsContract` |
| CI gate | `.github/workflows/ci.yml` 的 production contract job 必須使用相同 selector |
| Static gate | `node scripts/check-ci-contract-parity-contract.mjs` 與 `make ci-contract-parity-check` |

## Rate Limit

Rate limit 固定 API 的過載保護邊界，避免單一 client 持續壓垮 handler、queue 或 DB。此合約保護 `/jobs` 與 `/jobs/{id}`；`/livez`、`/readyz` 保持公開且不受限速影響。

```http
429 Too Many Requests
Content-Type: application/json
X-Request-ID: request-from-client
Retry-After: 60
```

```json
{
  "error": {
    "code": "rate_limited",
    "message": "rate limited"
  }
}
```

| 項目 | 合約 |
|---|---|
| 設定 | `RATE_LIMIT_REQUESTS_PER_MINUTE`，預設 `120` |
| Key | client IP；預設使用 TCP `RemoteAddr`，只有 trusted proxy 來源才採用 `X-Forwarded-For` 第一個 IP |
| Protected routes | `/jobs`、`/jobs/{id}` |
| Public routes | `/livez`、`/readyz`、`/metrics` |
| Trusted proxy env | `TRUSTED_PROXY_CIDRS=10.0.0.0/8,192.168.10.0/24` |
| Test gate | `go test ./internal/api -run 'TestRateLimitContract|TestRateLimitTrustedProxyContract' -count=1` 與 `node scripts/check-trusted-proxy-contract.mjs` |

若服務直接暴露在外部網段，`TRUSTED_PROXY_CIDRS` 應保持空值。若服務位於 Nginx、Envoy、API Gateway、Kubernetes ingress 或 load balancer 後方，只能把這些代理所在的內部 CIDR 加入信任清單，並由代理層清理外部傳入的 `X-Forwarded-For`。

## Migration Operation Contract

`cmd/migrate` 是部署操作合約的一部分。它不提供 HTTP endpoint，但會直接影響 schema 版本、release rollback 與 incident 排查，因此也需要可測的設定與版本紀錄。

| Env | 預設值 | 驗證 |
|---|---:|---|
| `DATABASE_URL` | 無 | 必填，空值 fail fast |
| `MIGRATIONS_DIR` | `migrations` | 不可為空白 |
| `MIGRATION_TIMEOUT` | `30s` | 正數 duration |

| 行為 | 合約 |
|---|---|
| Migration table | 啟動時建立 `schema_migrations(version, applied_at)` |
| Version key | SQL 檔名去掉 `.sql`，不可空白、不可含 whitespace |
| Re-run | 已存在於 `schema_migrations` 的 version 會被略過 |
| Apply | 每個新 SQL 檔在 transaction 內執行並記錄版本 |
| Test gate | `go test ./internal/config ./internal/migration -count=1` |
| Static gate | `node scripts/check-migration-contract.mjs` |

## Panic Recovery

若 handler、service 或 queue 發生未預期 panic，API 必須保留 request correlation 並回傳穩定錯誤格式。

```http
500 Internal Server Error
Content-Type: application/json
X-Request-ID: request-from-client
```

```json
{
  "error": {
    "code": "internal_error",
    "message": "internal error"
  }
}
```

## Request Timeout

若 handler 內部 request deadline 到期，API 必須明確回 timeout 合約，避免使用端把 timeout 當成未知伺服器錯誤處理。

```http
504 Gateway Timeout
Content-Type: application/json
X-Request-ID: request-from-client
```

```json
{
  "error": {
    "code": "request_timeout",
    "message": "request timeout"
  }
}
```

## Contract Test Gate

```bash
cd production-api-worker
make openapi-check
go test ./internal/api -run 'Test.*Contract' -count=1
go test ./internal/api -run 'TestAPIKeyAuthContract|TestSecurityHeadersContract' -count=1
go test ./internal/config -count=1
go test ./cmd/api-worker -run 'TestMonitoredSignalsContract' -count=1
go test ./internal/app -run 'TestCreateJobStopsDeadlockRetryWhenContextCanceled' -count=1
go test ./internal/worker -run 'Test.*Shutdown|TestConcurrentEnqueueAndShutdownDoesNotPanic' -count=1
node ../scripts/check-ci-quality-gate-contract.mjs
```

這個 gate 固定：

- `POST /jobs` 成功時回傳 `202 Accepted` 與穩定 job JSON 欄位。
- 不合法 request 回傳 `400` 與 `error.code=invalid_input`，包含 malformed JSON、unknown field、trailing JSON value 與空白 `name`。
- oversized request body 回傳 `413` 與 `error.code=payload_too_large`，且不排入 queue。
- 查詢不存在 job 回傳 `404` 與 `error.code=not_found`。
- queue 滿載時回傳 `503` 與 `error.code=queue_full`。
- 錯誤與成功回應都維持 `Content-Type: application/json`。
- client 提供的 `X-Request-ID` 需原樣回傳；未提供時需自動產生 `req-*`。
- draining 時 `/readyz` 需回 `503 Service Unavailable`，避免 shutdown 期間仍接收新流量。
- handler panic 需回 `500 internal_error` JSON，並保留原 `X-Request-ID`。
- request deadline exceeded 需回 `504 request_timeout`，並保留原 `X-Request-ID`。
- shutdown signal set 需同時包含 SIGINT 與 SIGTERM，避免正式部署收到 SIGTERM 時跳過 draining。
- 啟動設定需固定預設值、合法 env 與錯誤設定 fail-fast 行為。
- deadlock retry backoff 遇到 context cancellation / deadline 時需停止，不得繼續重試或 enqueue。
- Queue backpressure contract 需由 `node scripts/check-queue-backpressure-contract.mjs` 固定 bounded queue 滿載、`domain.ErrQueueFull`、`503 queue_full`、dropped metric 與 queue depth。
- queue shutdown 期間不可發生 `send on closed channel`；close 後新 enqueue 需回穩定錯誤。
