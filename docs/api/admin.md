# 管理与运维接口

> 状态：Draft ｜ 适用版本：v0.9.0 ｜ 最后更新：2026-11-10

本文描述**非工具类**端点：健康检查、服务元信息、统计、版本与内部运维端点。

---

## 1. 端点总览

| 方法 | 路径 | 鉴权 | 说明 |
| --- | --- | --- | --- |
| `GET` | `/api/health` | 无 | 进程健康（DB 状态、版本、uptime） |
| `GET` | `/api/v1/meta` | 无 | 服务元信息 |
| `GET` | `/api/v1/stats/summary` | 无 | 公开统计摘要 |
| `GET` | `/api/v1/stats/trend` | 无 | 公开调用趋势 |
| `GET` | `/api/v1/stats/popular` | 无 | 公开聚合（工具使用排行） |
| `GET` | `/api/v1/stats/overview` | `X-Stats-Token` | 详细统计 |
| `GET` | `/healthz` | 无 | 存活探针（无 I/O） |
| `GET` | `/readyz` | 无 | 就绪探针 |
| `GET` | `/internal/version` | 内部 | 详细版本信息 |
| `GET` | `/internal/metrics` | 内部 | Prometheus 指标 |

**内部端点**（`/internal/*`）**必须**在 `TOOLBIT_ENABLE_INTERNAL_ENDPOINTS=true` 时才注册，且**禁止**绑定到公网地址。

> `overview` 端点**仅在**配置了 `TOOLBIT_STATS_TOKEN` 时才注册；
> 未配置时该端点**不存在**（404），而不是「无 Token 也放行」。

---

## 2. GET /api/health

进程级健康检查。响应**不使用**统一信封（便于探针直接判断）。

```http
GET /api/health
```

```json
{
  "status": "ok",
  "version": "0.1.0",
  "commit": "a1b2c3d",
  "uptimeSeconds": 3600,
  "database": {
    "enabled": true,
    "ok": true,
    "events": 1284
  },
  "tools": {
    "total": 70,
    "enabled": 70
  }
}
```

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `status` | string | `ok` \| `degraded` |
| `version` | string | 语义化版本 |
| `commit` | string | 短 commit sha |
| `uptimeSeconds` | number | 进程运行时长 |
| `database.ok` | boolean | 统计库可写 |
| `tools.total` / `tools.enabled` | number | catalog 工具总数 / 启用数 |

**注意**：`status: degraded` 时 HTTP 状态仍为 `200`（进程还活着），由监控系统判断是否告警。

---

## 3. GET /api/v1/meta

```http
GET /api/v1/meta
```

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "name": "Toolbit",
    "version": "0.1.0",
    "commit": "a1b2c3d",
    "builtAt": "2026-10-27T08:00:00Z",
    "goVersion": "go1.25.0",
    "locales": ["zh-CN", "en-US"],
    "defaultLocale": "zh-CN",
    "features": {
      "network": true,
      "stats": true,
      "rateLimit": true
    },
    "apiVersion": "v1",
    "catalog": {
      "schemaVersion": 1,
      "total": 104,
      "enabled": 104,
      "source": "embedded",
      "path": "",
      "hash": "1a2b3c4d",
      "updatedAt": "2026-10-27T08:00:00Z"
    }
  },
  "error": null,
  "meta": { "durationMs": 0, "inputBytes": 0, "outputBytes": 384, "warnings": [] },
  "requestId": "…"
}
```

前端**必须**用 `locales` / `defaultLocale` 决定可用语言，**禁止**硬编码语言列表。

---

## 4. GET /api/v1/stats/summary

公开的统计摘要，供统计页顶部的数字卡使用。

```http
GET /api/v1/stats/summary
```

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "liveVisitors": 12,
    "todayCalls": 1542,
    "todayVisitors": 320,
    "totalCalls": 15420,
    "totalVisitors": 4820,
    "tools": 104,
    "categories": 10
  },
  "error": null,
  "meta": { "durationMs": 2, "inputBytes": 0, "outputBytes": 168, "warnings": [] },
  "requestId": "…"
}
```

| 字段 | 说明 |
| --- | --- |
| `liveVisitors` | 实时在线：最近 **2 分钟**内有工具调用的独立访客数 |
| `todayCalls` | 今日调用次数 |
| `todayVisitors` | 今日独立访客数 |
| `totalCalls` | 累计调用次数 |
| `totalVisitors` | 累计独立访客数 |
| `tools` | catalog 中**已启用**的工具数 |
| `categories` | catalog 中的分类数 |

**必须**

- `tools` 与 `categories` 取自 catalog 快照，**不**查统计库；
- 统计**未启用**时返回**全零值**（工具数与分类数除外），**不**返回错误；
- 「实时在线」是**近似值**：静止阅读页面的访客不计入。

---

## 5. GET /api/v1/stats/trend

公开的调用趋势。

```http
GET /api/v1/stats/trend?range=24h
```

| 参数 | 类型 | 默认 | 说明 |
| --- | --- | --- | --- |
| `range` | string | `24h` | `24h`（按小时）或 `30d`（按天）；非法值回退到 `24h` |

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "range": "24h",
    "points": [
      { "label": "2026-11-10T12:00:00Z", "calls": 42, "visitors": 0 },
      { "label": "2026-11-10T13:00:00Z", "calls": 58, "visitors": 0 }
    ]
  },
  "error": null,
  "meta": { "durationMs": 3, "inputBytes": 0, "outputBytes": 512, "warnings": [] },
  "requestId": "…"
}
```

**必须**

- `points` 序列**连续**：没有数据的时间段也返回（计数为 `0`），前端可直接画图；
- `24h` 返回 24 个点（按小时），`30d` 返回 30 个点（按天）；
- `visitors` 只在**天粒度**有意义，小时粒度固定为 `0`；
- 统计**未启用**时返回**空数组**，**不**返回错误。

---

## 6. GET /api/v1/stats/popular

公开的匿名聚合，用于首页展示「热门工具」。

```http
GET /api/v1/stats/popular?days=7&limit=10
```

| 参数 | 类型 | 默认 | 说明 |
| --- | --- | --- | --- |
| `days` | int | 7 | 统计窗口（1–90） |
| `limit` | int | 10 | 返回条数（1–50） |

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "days": 7,
    "totalCalls": 15420,
    "items": [
      {
        "slug": "base64",
        "category": "encoding",
        "calls": 3820,
        "viewers": 420,
        "successRate": 0.998
      },
      {
        "slug": "json-format",
        "category": "formatting",
        "calls": 2140,
        "viewers": 310,
        "successRate": 0.995
      }
    ]
  },
  "error": null,
  "meta": { "durationMs": 3, "inputBytes": 0, "outputBytes": 512, "warnings": [] },
  "requestId": "…"
}
```

**必须**

- 只返回**聚合**结果，**不**返回任何可关联到个人的信息；
- `viewers` 是该工具在窗口内的**独立访客数**（跨窗口去重，不是逐日累加）；
- 参数越界**必须**回退到默认值（**不**报错），避免前端抖动；
- 统计**未启用**时返回 `data.items = []` 与 `totalCalls = 0`，**不**返回错误。

**禁止**在此端点暴露 IP、UA、时间戳序列等高基数维度。

---

## 7. GET /api/v1/stats/overview

详细统计，**需要** `X-Stats-Token`。

```http
GET /api/v1/stats/overview?days=30
X-Stats-Token: <token>
```

```json
{
  "code": 0,
  "message": "ok",
  "data": {
    "days": 30,
    "totalCalls": 68320,
    "byCategory": [
      { "category": "encoding", "calls": 20130, "errors": 61, "successRate": 0.997 }
    ],
    "byDay": [
      { "day": "2026-10-27", "calls": 2410, "errors": 12 }
    ],
    "byErrorCode": [
      { "code": "INVALID_FIELD", "count": 87 }
    ],
    "byTool": [
      { "slug": "base64", "calls": 3820, "errors": 5, "avgDurationMs": 2 }
    ],
    "slowest": [
      { "slug": "keygen", "avgDurationMs": 312 }
    ]
  },
  "error": null,
  "meta": { "durationMs": 12, "inputBytes": 0, "outputBytes": 4096, "warnings": [] },
  "requestId": "…"
}
```

**鉴权行为**

| 情况 | 响应 |
| --- | --- |
| Token 正确 | `200` + 数据 |
| Token 错误 | `401` + `STATS_UNAUTHORIZED` |
| Token 缺失 | `401` + `STATS_UNAUTHORIZED` |
| **未配置** Token | `404` + `TOOL_NOT_FOUND`（端点不存在） |

**必须**

- Token 通过环境变量配置，**禁止**硬编码；
- Token 比较**必须**使用**常数时间**比较（防时序侧信道）；
- 端点**必须**不写缓存（`Cache-Control: no-store`）。

---

## 8. 探针端点

### 8.1 GET /healthz

存活探针。**不执行任何 I/O**，进程能响应即 `200`。

```http
GET /healthz
```

```text
ok
```

### 8.2 GET /readyz

就绪探针。检查项：

| 检查 | 失败含义 |
| --- | --- |
| 静态目录可读 | 前端资源未正确挂载 |
| catalog 已加载 | 工具目录解析失败 |
| SQLite 可写（若启用统计） | 数据卷权限错误 |
| 迁移版本匹配 | 需要执行数据库迁移 |

```http
GET /readyz
```

```json
{
  "status": "ready",
  "checks": {
    "static": "ok",
    "catalog": "ok",
    "database": "ok"
  }
}
```

任一检查失败 → `503` + `status: "not_ready"`。

**必须**给检查设置 ≤ 2 秒的超时。

---

## 9. 内部端点

**仅在** `TOOLBIT_ENABLE_INTERNAL_ENDPOINTS=true` 时注册。

### 9.1 GET /internal/version

```json
{
  "version": "0.1.0",
  "commit": "a1b2c3d4e5f6",
  "buildTime": "2026-10-27T08:00:00Z",
  "goVersion": "go1.25.0",
  "platform": "linux/amd64",
  "catalogTools": 104,
  "catalogEnabled": 104
}
```

### 9.2 GET /internal/metrics

Prometheus 文本格式：

```text
# HELP toolbit_requests_total Total tool requests.
# TYPE toolbit_requests_total counter
toolbit_requests_total{slug="base64",status="200"} 3820
toolbit_requests_total{slug="base64",status="400"} 5
# HELP toolbit_request_duration_ms Tool request duration in milliseconds.
# TYPE toolbit_request_duration_ms histogram
toolbit_request_duration_ms_bucket{slug="base64",le="5"} 3800
toolbit_request_duration_ms_bucket{slug="base64",le="10"} 3820
toolbit_request_duration_ms_sum{slug="base64"} 8012
toolbit_request_duration_ms_count{slug="base64"} 3820
```

可用指标清单见 [../standards/07-observability.md §4](../standards/07-observability.md)。

**禁止**在指标标签中使用 `slug` 以外的高基数维度（如 `requestId`）。

---

## 10. 响应头

除工具端点外，本组端点**不**强制 `no-store`：

| 端点 | `Cache-Control` |
| --- | --- |
| `/api/health` | `no-store` |
| `/api/v1/meta` | `public, max-age=60` |
| `/api/v1/tools` | `public, max-age=60`（带 `ETag`） |
| `/api/v1/stats/summary` | `public, max-age=15` |
| `/api/v1/stats/trend` | `public, max-age=15` |
| `/api/v1/stats/popular` | `public, max-age=300` |
| `/api/v1/stats/overview` | `no-store` |
| `/healthz` / `/readyz` | `no-store` |
| `/internal/*` | `no-store` |

---

## 11. 运维脚本

### 11.1 容器内健康检查

```dockerfile
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
  CMD ["/app/toolbit", "healthcheck"]
```

`toolbit healthcheck` 子命令（实现见 `backend/cmd/toolbit/healthcheck.go`）：

- 访问 `http://127.0.0.1:<TOOLBIT_ADDR 的端口>/readyz`，端口取自 `TOOLBIT_ADDR`（默认 `:30234`）；
- 监听地址为 `:port` / `0.0.0.0:port` / `[::]:port` 时，统一探回环地址；
- 状态非 `200`、连接失败或超时（> 3 秒）时**退出码 1**；
- 成功时退出码 `0`，stdout 只输出 `ok`；
- 未知子命令**退出码 2**（不回落到启动服务）；
- **不**输出敏感信息：不打印响应体、不打印配置值。

### 11.2 冒烟检查

```bash
curl -fsS http://localhost:30234/readyz >/dev/null
curl -fsS http://localhost:30234/api/v1/tools | head -c 200
curl -fsS -X POST http://localhost:30234/api/v1/tools/base64 \
  -H 'Content-Type: application/json' \
  -d '{"operation":"encode","input":{"data":"ok","encoding":"utf8"},"outputEncoding":"base64"}'
```

---

## 12. 统计模型

事件结构（**不**含任何用户内容）：

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `ts` | int | Unix 毫秒 |
| `day` | string | `YYYY-MM-DD`（按日聚合用） |
| `slug` | string | 工具标识 |
| `category` | string | 分类 |
| `ok` | bool | 是否成功 |
| `status` | int | HTTP 状态 |
| `errorCode` | string | 错误码（成功时为空） |
| `durationMs` | int | 耗时 |
| `reqBytes` | int | 请求字节数 |
| `respBytes` | int | 响应字节数 |
| `visitorKey` | string | 访客键（浏览器随机标识的**不可逆哈希**，可空） |
| `ipDayHash` | string | 日盐 IP 哈希（**每日轮换**，可空） |

**必须**

- 写入**异步**（内存 channel + 批量事务）；
- 队列满**丢弃**事件并计数，**禁止**阻塞请求；
- `visitorKey` 与 `ipDayHash` **必须**不可逆，且**不得**单独用于跨工具关联；
- 两者**都为空**的行**不参与**访客去重。

**访客标识的输入**

- 浏览器把本地随机标识放在 `X-Visitor-Id` 请求头；
- 服务端只接受 `[A-Za-z0-9_-]{1,64}` 的标识，**其它一律丢弃**；
- 标识原值**不**入库、不入日志；入库的是 `HMAC(实例密钥, 原值)` 的前 16 字节。

**禁止**记录请求体、参数内容、原始 IP、User-Agent 原文、浏览器随机标识原值。

---

## 13. 相关文档

- [README.md](README.md) —— API 总览
- [errors.md](errors.md) —— 错误码全集
- [../deploy.md](../deploy.md) —— 部署与配置
- [../standards/07-observability.md](../standards/07-observability.md) —— 可观测性规范
- [../standards/08-deploy.md](../standards/08-deploy.md) —— 部署规范
