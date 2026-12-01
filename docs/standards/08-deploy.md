# 部署规范

> 状态：Draft ｜ 适用版本：v0.1.0 ｜ 最后更新：2026-11-18

---

## 1. 交付形态

| 形态 | 用途 | 说明 |
| --- | --- | --- |
| Docker 镜像 | 主力 | 单容器包含前端静态资源 + Go 后端 + Tongsuo 运行库 |
| 源码构建 | 二次开发 | `make build` 产出 `bin/toolbit` + `frontend/dist` |

**必须**提供 Dockerfile 与 `docker-compose.yml`，位置为：

| 文件 | 路径 |
| --- | --- |
| Dockerfile | `deployments/Dockerfile` |
| 编排 | `deployments/docker-compose.yml` |
| 变量模板 | `deployments/.env.example` |
| 构建上下文排除 | `.dockerignore`（仓库根） |

编排统一通过 `make docker-*` 目标调用，**不**要求在仓库根直接 `docker compose up`。

**禁止**提供「需要用户在宿主机单独安装 Tongsuo」的部署方式作为唯一路径。

---

## 2. 镜像

### 2.1 多阶段

```text
tongsuo   →  编译 Tongsuo 8.5.0 → /opt/tongsuo（--libdir=lib64 shared enable-ntls）
frontend  →  pnpm install --frozen-lockfile && pnpm build → frontend/dist
backend   →  go build（CGO_ENABLED=1，链接 /opt/tongsuo）
runtime   →  拷贝二进制 + dist + Tongsuo 运行库 + CA 证书
```

**必须**

- 运行时镜像**不含** Go / Node / 编译工具链；
- Tongsuo 安装前缀 `/opt/tongsuo`、共享库目录 **`lib64`**：这两位是 `tongsuo-go` 的 cgo 指令
  与 rpath 里写死的路径，**不是**可自由选择的约定；交叉构建 arm64 时默认会装到 `lib`，
  因此**必须**显式 `--libdir=lib64`；
- Tongsuo 共享库用 `-Wl,-rpath,/opt/tongsuo/lib64` 链接（**禁止**依赖 `LD_LIBRARY_PATH`）；
- 运行时镜像内 Tongsuo 库路径与 rpath **必须**一致；连同 `OPENSSLDIR`（`/opt/tongsuo/ssl`）一起拷入运行镜像；
- 源码包**必须**先按 sha256 校验再解包，**禁止**免校验下载；
- 铜锁版本与源码包 sha256 **必须**在 `deployments/Dockerfile` 与
  `.github/workflows/ci.yml` 两处**同步**，且与 `scripts/build-tongsuo.sh` 的默认值一致；
  升级铜锁时**必须**同步 bump CI 的缓存键前缀（`tongsuo-v1-`），否则会命中旧缓存；
- 基础镜像按**标签**声明（三个基础镜像均在 Dockerfile 顶部以 `ARG ...` 声明），**不固定 digest**：
  上游安全更新随标签自动生效，代价是同一标签可能漂移、构建不保证逐位可复现；
  升级基础镜像属于独立变更，需重跑构建与冒烟；
- Go 模块代理与校验和数据库**必须**以**构建期 `ARG`** 提供（`GOPROXY` / `GOSUMDB`），
  默认值指向可达的镜像源（`goproxy.cn` / `sum.golang.google.cn`）；
  运行镜像**禁止**设置这两个变量（同 `LD_LIBRARY_PATH` / `GOPATH` 的约束）；
- 非 root 用户：`app`，UID/GID **必须**为 `10001:10001`；
- `WORKDIR /app`；
- 数据目录 `/app/data`（统计库），**必须**属主 `10001:10001`；
- 暴露 `30234`；
- `ENTRYPOINT ["/app/toolbit"]`（exec 形式，**必须**让进程收到 SIGTERM）；
- `STOPSIGNAL SIGTERM`；
- `HEALTHCHECK` **必须**调用内置子命令 `/app/toolbit healthcheck`（见 [admin.md §11.1](../api/admin.md#111-容器内健康检查)），
  **禁止**为探活往运行镜像里安装 `curl` / `wget`。

### 2.2 基础镜像选择

| 阶段 | 基础镜像 | 说明 |
| --- | --- | --- |
| `tongsuo` / `backend` | `golang:1.25-bookworm` | 编译 Tongsuo 与后端（需要 cgo 工具链） |
| `frontend` | `node:22-alpine` | 仅构建阶段，**不进**运行镜像 |
| `runtime` | `debian:bookworm-slim` | 运行期需要 glibc |

- 运行时基于 **debian slim**（需 `ca-certificates` 与 glibc）；
- 运行镜像与构建镜像**必须**同一 Debian 代次（`bookworm`），否则 glibc 版本不一致可能导致运行期报错；
- **禁止**基于 `alpine`（musl 与 tongsuo-go 的 cgo 兼容性风险高）；
- **禁止**基于 `scratch`（Tongsuo 需要 glibc 与 CA）。

---

## 3. 配置

全部通过**环境变量**注入，前缀 `TOOLBIT_`。

完整变量、默认值与取值说明统一见 [部署指南 §3](../deploy.md#3-配置项)；源码定义位于 `backend/internal/config`。

**必须**

- 启动时校验全部配置，**禁止**静默使用非法值的默认值；
- 未知的环境变量**必须**在启动日志中列出（帮助排错），但**不**报错；
- 配置**不**支持运行时热更新——**唯一例外**是 `TOOLBIT_CATALOG_FILE`：
  它指向的目录文件被**轮询**（2 秒粒度），改动会在数秒内生效，
  无需重启也无需重新编译。重载失败时**保留旧配置**并记警告。

---

## 4. 优雅退出

**必须**

- 收到 `SIGINT` / `SIGTERM` 后：停止接受新请求 → 等待进行中请求（≤ `TOOLBIT_SHUTDOWN_TIMEOUT`）→ 关闭统计写入 → 关闭数据库 → 退出；
- 超时未完成**必须**强制退出（exit code 1）；
- **禁止**在收到信号后立即 `os.Exit` 而不等待。

**必须**在 Docker 中用 `STOPSIGNAL SIGTERM`（默认即是）。

---

## 5. Docker Compose

本地验收使用 `make docker-smoke` 核对运行中服务在 `/api/v1/meta` 返回的
`commit` 与当前 `HEAD` 是否一致。有未提交的源代码改动时，验收前运行
`make docker-up` 重新构建。

编排文件为 [`deployments/docker-compose.yml`](../../deployments/docker-compose.yml)，构建上下文为仓库根；运行命令见 [部署指南 §1](../deploy.md#1-方式一docker推荐)。

**必须**

- **必须**使用**命名卷**（不用 bind mount，避免属主与权限问题，见 §9）；
- 环境变量保留 `TOOLBIT_*` 原名，**禁止**在编排层再发明一套别名（文档、`.env`、编排三处同名）；
- `read_only: true` + `tmpfs` 只在确有必要时启用；
- `cap_drop: ALL`、`no-new-privileges:true`；
- **禁止**在 compose 中写明文密钥（本项目无密钥需求，但口令类配置**必须**走 `.env` 且 `.env` 已在 `.gitignore`）。

---

## 6. 反向代理

本服务**不内置 TLS**（见 [architecture.md D8](../architecture.md)）。对外暴露**必须**由反向代理终止 TLS。

**必须**：

- 设置 `X-Forwarded-Proto` / `X-Forwarded-For`；
- 若启用 `TOOLBIT_TRUST_PROXY=true`，代理**必须**覆写而非追加这些头；
- 反向代理**必须**限制上传体积（与 `TOOLBIT_MAX_BODY_BYTES` 协调）；
- WebSocket 路径**必须**允许升级（`ssl-check` 的 `/stream` 端点）。

反代示例与代理信任配置统一见 [部署指南 §4](../deploy.md#4-反向代理与-tls)。

---

## 7. 资源限制

**必须**在部署侧设置：

| 资源 | 建议值 |
| --- | --- |
| CPU | ≤ 2 核（重操作并发已限为 2） |
| 内存 | ≤ 1 GB（文件加密峰值 ≈ 2×chunkSize） |
| 磁盘 | 数据卷 ≥ 1 GB（统计库 + 90 天保留） |
| `ulimit -n` | ≥ 4096 |
| `ulimit -u` | ≥ 4096 |

**必须**设置容器内存上限，避免单次大文件请求 OOM。

---

## 8. CI/CD

### 8.0 工作流

CI 定义在 `.github/workflows/ci.yml`（GitHub Actions），分为四个作业：

| 作业 | 内容 | 依赖 |
| --- | --- | --- |
| `backend` | `scripts/build-tongsuo.sh` → `make vet` → `make test` → `golangci-lint` → `govulncheck` | 铜锁 8.5.0 |
| `frontend` | `make lint-web` → `make test-web` → `make build-web` → `make check-budget` → `pnpm audit` | — |
| `docs` | `make lint-md` → `make check-docs` → `make check-accent` | — |
| `image` | 构建镜像 → 容器冒烟 → Trivy 扫描 | `backend`、`frontend` |

**必须**

- CI 编译的铜锁版本**必须**与镜像一致（同为 8.5.0），且**必须**校验源码包 sha256；
- 铜锁编译耗时以分钟计，**必须**用 `actions/cache` 缓存安装目录，缓存键含铜锁版本与脚本内容哈希；
- CI 的闸门**必须**与本地闸门一致：本地以 `make verify` 为唯一闸口，
  CI 的步骤**必须**复用 `make` / `pnpm` 目标，**禁止**另写一套命令；
- 合并前**必须**跑 `govulncheck` 与镜像扫描（见 [06-security.md](06-security.md)）；
- 铜锁版本升级**必须**同步 bump 缓存键前缀，避免旧缓存命中导致「编了旧版本」。

### 8.1 发布流程

当前 CI 只做校验、构建和扫描，不推送镜像。镜像发布是独立步骤，标签规则如下。

### 8.2 镜像标签

| 标签 | 指向 |
| --- | --- |
| `0.1.0` | 语义化版本（不可变） |
| `0.1` | 次版本（可移动） |
| `latest` | 最新正式版（可移动） |
| `sha-<short>` | 特定 commit（不可变） |

**必须**至少推 `0.1.0` 与 `sha-<short>`。

**禁止**给可变标签做「就地覆盖」而不重新构建（缓存失效）。

---

## 9. 运维陷阱（已实测）

| 陷阱 | 现象 | 处理 |
| --- | --- | --- |
| bind mount 目录属主 | 容器内 UID 10001 **写不进去** → `unable to open database file` | **必须**用命名卷 |
| `docker cp` 恢复的数据 | 属主是执行 cp 的宿主机用户 | 恢复后 `chown 10001:10001` |
| `.env` 被提交 | 一次 `git add .` 泄露 | `.gitignore` **必须**含 `.env`（已含） |
| 宿主机 socket 挂载 | 镜像内 UID 不在 socket 所属组 → 权限拒绝 | `--group-add <socket gid>` |

---

## 10. 升级流程

具体升级、回滚及就绪验证命令见 [部署指南 §8](../deploy.md#8-升级)。

**必须**：升级**不得**删除数据卷。数据库迁移**必须**向前兼容（只增列 / 加表）。

**禁止**跨大版本直接升级（需按 changelog 逐版本执行）。

---

## 11. 备份

需要备份的内容：

| 内容 | 位置 | 必要性 |
| --- | --- | --- |
| 统计库 | `/app/data/toolbit.db` | 可选（匿名数据） |
| 配置 | 部署环境变量 / `.env` | 必需（外部管理） |
| 镜像 | 镜像仓库 | 必需 |

**禁止**备份用户提交的密钥材料（本项目不持久化）。

备份 SQLite **必须**用 `.backup` 命令或 `VACUUM INTO`，**禁止**在写入期间直接拷贝文件。

---

## 12. 禁止清单

- ❌ 基于 `alpine` / `scratch` 构建运行镜像。
- ❌ 依赖 `LD_LIBRARY_PATH` 找 Tongsuo 库。
- ❌ 容器内以 root 运行服务。
- ❌ bind mount 数据目录（属主问题）。
- ❌ 内置 TLS 到应用层。
- ❌ 公开 `/internal/*` 端点。
- ❌ 升级时删除数据卷。
- ❌ 在 compose / 仓库中写明文口令。
- ❌ 跳过 Tongsuo 源码包的 sha256 校验。
- ❌ 为容器探活往运行镜像里装 `curl` / `wget`（用内置 `healthcheck` 子命令）。
