/**
 * API 客户端。
 *
 * 后端通信的**唯一**入口：组件内禁止直接 `fetch`。
 * 统一拆信封，并把 `error.code` 映射为本地化文案。
 */
import { visitorHeaders } from '@/composables/useVisitorId'
import type { Envelope, Meta, MetaResponse, Warning } from '@/types/api'
import type { CSRPresetsData } from '@/types/csr'
import type { NginxDirectivesData } from '@/types/nginx'
import type { CatalogResponse } from '@/types/tools'

/** API 基地址；默认与前端同源。 */
const API_BASE = import.meta.env.VITE_API_BASE ?? ''

/** 默认超时（毫秒）。 */
export const DEFAULT_TIMEOUT_MS = 30_000

/**
 * API 错误。
 *
 * 携带机器可读错误码与可插值参数，由调用方本地化。
 */
export class ApiError extends Error {
  /** HTTP 状态码。 */
  readonly status: number
  /** 机器可读错误码。 */
  readonly code: string
  /** 可插值参数。 */
  readonly params: Record<string, unknown>
  /** 请求标识。 */
  readonly requestId: string

  constructor(
    status: number,
    code: string,
    message: string,
    params: Record<string, unknown> = {},
    requestId = '',
  ) {
    super(message)
    this.name = 'ApiError'
    this.status = status
    this.code = code
    this.params = params
    this.requestId = requestId
  }

  /** 是否为「用户主动取消」。 */
  get isCanceled(): boolean {
    return this.code === 'CANCELED'
  }
}

/** 请求选项。 */
export interface RequestOptions {
  /** 外部取消信号。 */
  signal?: AbortSignal
  /** 超时（毫秒）。 */
  timeoutMs?: number
  /** 附加请求头。 */
  headers?: Record<string, string>
}

/** 工具执行结果。 */
export interface ToolCallResult<T = unknown> {
  /** 业务数据。 */
  data: T
  /** 执行元信息。 */
  meta: Meta
}

/** 把 AbortError 归一化成 CANCELED 错误码。 */
function toCancelError(): ApiError {
  return new ApiError(0, 'CANCELED', 'request canceled')
}

/** 把任意异常归一化成 ApiError。 */
function toApiError(err: unknown): ApiError {
  if (err instanceof ApiError) {
    return err
  }
  if (err instanceof DOMException && err.name === 'AbortError') {
    return toCancelError()
  }
  return new ApiError(0, 'NETWORK_ERROR', err instanceof Error ? err.message : 'network error')
}

/**
 * 合并取消信号与超时。
 *
 * 超时用独立的 AbortController，与外部信号合并：
 * 外部取消时不再触发超时定时器。
 */
function withTimeout(
  signal: AbortSignal | undefined,
  timeoutMs: number,
): { signal: AbortSignal; cleanup: () => void } {
  const controller = new AbortController()
  const timer = setTimeout(() => controller.abort(new DOMException('timeout', 'TimeoutError')), timeoutMs)

  const onAbort = () => controller.abort(signal?.reason)
  if (signal) {
    if (signal.aborted) {
      controller.abort(signal.reason)
    } else {
      signal.addEventListener('abort', onAbort, { once: true })
    }
  }

  return {
    signal: controller.signal,
    cleanup: () => {
      clearTimeout(timer)
      signal?.removeEventListener('abort', onAbort)
    },
  }
}

/**
 * 执行一次 API 调用并拆信封。
 *
 * 后端约定：HTTP 状态码等于信封的 `code` 字段。
 */
export async function request<T>(
  path: string,
  init: RequestInit,
  options: RequestOptions = {},
): Promise<ToolCallResult<T>> {
  const timeoutMs = options.timeoutMs ?? DEFAULT_TIMEOUT_MS
  const { signal, cleanup } = withTimeout(options.signal, timeoutMs)

  let response: Response | undefined
  let envelope: Envelope<T>
  try {
    response = await fetch(`${API_BASE}${path}`, {
      ...init,
      signal,
      headers: {
        Accept: 'application/json',
        ...options.headers,
        ...init.headers,
      },
    })

    // ⚠️ 响应体必须在**同一个 try** 里读取：
    // fetch 收到响应头就已完成，超时计时器与外部取消监听不能提前清理。
    // 否则响应头立即返回但 body 慢传 / 悬挂时，超时完全失效，
    // 卸载时的外部取消也传不到内部 signal。
    envelope = (await response.json()) as Envelope<T>
  } catch (err) {
    if (signal.aborted) {
      if (options.signal?.aborted) {
        throw toCancelError()
      }
      throw new ApiError(0, 'TIMEOUT', 'request timeout')
    }
    if (err instanceof ApiError) {
      throw err
    }
    // 响应体不是合法 JSON。
    if (err instanceof SyntaxError) {
      throw new ApiError(
        response?.status ?? 0,
        'INVALID_RESPONSE',
        `unexpected response body (status ${response?.status ?? 0})`,
      )
    }
    throw toApiError(err)
  } finally {
    cleanup()
  }

  if (!response.ok || envelope.code !== 0 || envelope.error !== null) {
    const payload = envelope.error
    throw new ApiError(
      envelope.code || response.status,
      payload?.code ?? 'INTERNAL_ERROR',
      envelope.message || 'request failed',
      payload?.params ?? {},
      envelope.requestId,
    )
  }

  const meta: Meta = envelope.meta ?? {
    durationMs: 0,
    inputBytes: 0,
    outputBytes: 0,
    warnings: [],
  }

  return { data: envelope.data as T, meta }
}

/** 拉取工具目录。 */
/**
 * 流式工具的 WebSocket 端点地址。
 *
 * 只有流式工具（当前为 `ssl-check`）使用；与 REST 共用同一个 API 基址，
 * 协议按当前页面是否 HTTPS 自动切换 `ws` / `wss`。
 */
export function streamURL(slug: string): string {
  const origin = window.location.origin
  const base = API_BASE === '' ? origin : new URL(API_BASE, origin).toString().replace(/\/+$/, '')
  const url = new URL(`${base}/api/v1/tools/${encodeURIComponent(slug)}/stream`, origin)
  url.protocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
  return url.toString()
}

/**
 * 拉取工具目录。
 *
 * 目录响应带 ETag：这里做**条件请求**（`If-None-Match`），
 * 内容未变时服务端返回 304（**无响应体**），直接复用上一次的响应体。
 *
 * 外部目录文件（`TOOLBIT_CATALOG_FILE`）在运行期可变，
 * 服务端对该来源返回 `Cache-Control: no-cache`，
 * 因此禁用一个工具后，入口会在下一次拉取时消失。
 *
 * 304 没有响应体，因此这个方法**不走**通用的 `request()`（它假定有信封）。
 */
export async function fetchCatalog(
  options: RequestOptions = {},
): Promise<ToolCallResult<CatalogResponse>> {
  const timeoutMs = options.timeoutMs ?? DEFAULT_TIMEOUT_MS
  const { signal, cleanup } = withTimeout(options.signal, timeoutMs)

  const headers: Record<string, string> = {
    Accept: 'application/json',
    ...options.headers,
  }
  if (catalogCache.etag !== null) {
    headers['If-None-Match'] = catalogCache.etag
  }

  let response: Response | undefined
  let envelope: Envelope<CatalogResponse>
  try {
    response = await fetch(`${API_BASE}/api/v1/tools`, {
      method: 'GET',
      signal,
      headers,
    })

    // 304：内容未变，复用缓存（没有响应体可读）。
    if (response.status === 304 && catalogCache.data !== null) {
      return { data: catalogCache.data, meta: catalogCache.meta }
    }

    // 响应体在同一个 try 里读取：超时与取消一直有效。
    envelope = (await response.json()) as Envelope<CatalogResponse>
  } catch (err) {
    if (signal.aborted) {
      if (options.signal?.aborted) {
        throw toCancelError()
      }
      throw new ApiError(0, 'TIMEOUT', 'request timeout')
    }
    if (err instanceof ApiError) {
      throw err
    }
    if (err instanceof SyntaxError) {
      throw new ApiError(
        response?.status ?? 0,
        'INVALID_RESPONSE',
        `unexpected response body (status ${response?.status ?? 0})`,
      )
    }
    throw toApiError(err)
  } finally {
    cleanup()
  }

  if (!response || !response.ok || envelope.code !== 0 || envelope.error !== null) {
    const payload = envelope.error
    throw new ApiError(
      envelope.code || response?.status || 0,
      payload?.code ?? 'INTERNAL_ERROR',
      envelope.message || 'request failed',
      payload?.params ?? {},
      envelope.requestId,
    )
  }

  const meta: Meta = envelope.meta ?? {
    durationMs: 0,
    inputBytes: 0,
    outputBytes: 0,
    warnings: [],
  }

  catalogCache.etag = response.headers.get('ETag')
  catalogCache.data = envelope.data as CatalogResponse
  catalogCache.meta = meta
  return { data: catalogCache.data, meta }
}

/** 目录响应的本地缓存：用于 ETag 协商与 304 复用。 */
const catalogCache: { etag: string | null; data: CatalogResponse | null; meta: Meta } = {
  etag: null,
  data: null,
  meta: { durationMs: 0, inputBytes: 0, outputBytes: 0, warnings: [] },
}

/**
 * 拉取服务元信息。
 *
 * 用于「关于」弹窗：版本、构建信息、功能开关与工具目录的状态。
 * 该端点**不含**用户数据，可缓存。
 */
export function fetchMeta(options: RequestOptions = {}): Promise<ToolCallResult<MetaResponse>> {
  return request<MetaResponse>('/api/v1/meta', { method: 'GET' }, options)
}

/**
 * 拉取 Nginx 指令目录。
 *
 * 目录是**只读**的静态快照，响应带 ETag 与 Cache-Control，
 * 浏览器与中间代理都能缓存；因此这里不做本地缓存，
 * 交给 HTTP 层处理。
 */
export function fetchNginxDirectives(
  version: string,
  options: RequestOptions = {},
): Promise<ToolCallResult<NginxDirectivesData>> {
  const query = version === '' ? '' : `?version=${encodeURIComponent(version)}`
  return request<NginxDirectivesData>(
    `/api/v1/tools/nginx-config/directives${query}`,
    { method: 'GET' },
    options,
  )
}

/**
 * 拉取 CSR 用途预设。
 *
 * 预设是**只读**的静态目录，响应带 ETag 与 Cache-Control，
 * 浏览器与中间代理都能缓存；因此这里不做本地缓存，
 * 交给 HTTP 层处理。
 */
export function fetchCSRPresets(
  options: RequestOptions = {},
): Promise<ToolCallResult<CSRPresetsData>> {
  return request<CSRPresetsData>('/api/v1/tools/csr-gen/presets', { method: 'GET' }, options)
}

/**
 * 执行一个工具。
 *
 * 请求体为 JSON；二进制（multipart）工具用 `callToolBinary`。
 *
 * 请求自动带上 `X-Visitor-Id` 访客标识：
 * 服务端把它哈希成伪匿名键后用于统计去重，原值不保留。
 * 目录与统计请求**不**带该标识——它们不是工具调用。
 */
export function callTool<T = unknown>(
  slug: string,
  payload: unknown,
  options: RequestOptions = {},
): Promise<ToolCallResult<T>> {
  return request<T>(
    `/api/v1/tools/${encodeURIComponent(slug)}`,
    {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', ...visitorHeaders() },
      body: JSON.stringify(payload),
    },
    options,
  )
}

/** 二进制工具的调用结果。 */
export interface BinaryCallResult {
  /** 响应体。 */
  blob: Blob
  /** 建议的文件名（来自 Content-Disposition）。 */
  filename: string
  /** 执行元信息。 */
  meta: Meta
}

/** 二进制请求的选项。 */
export interface BinaryRequestOptions extends RequestOptions {
  /** 上传进度回调。 */
  onUploadProgress?: (loaded: number, total: number) => void
}

/**
 * 执行一个返回二进制流的工具。
 *
 * multipart 工具的响应**不套**统一信封：
 *   - 成功 → `application/octet-stream`，警告走 `X-Warnings` 响应头；
 *   - 失败 → 仍是 JSON 信封（错误在响应头发出之前就能确定）。
 *
 * 因此这里按 Content-Type 分流：二进制取 blob，JSON 走信封拆包。
 *
 * ⚠️ 这里用 XMLHttpRequest 而不是 fetch：
 * fetch **不提供**上传进度事件，而本工具可能上传 100 MB，
 * 没有进度用户会以为卡死了。
 */
export function callToolBinary(
  slug: string,
  form: FormData,
  options: BinaryRequestOptions = {},
): Promise<BinaryCallResult> {
  const timeoutMs = options.timeoutMs ?? DEFAULT_TIMEOUT_MS
  const url = `${API_BASE}/api/v1/tools/${encodeURIComponent(slug)}`

  return new Promise<BinaryCallResult>((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('POST', url)
    xhr.responseType = 'blob'
    xhr.timeout = timeoutMs
    xhr.setRequestHeader('Accept', 'application/octet-stream, application/json')

    // ⚠️ 访客标识与调用方自定义头**必须**一并带上：
    // 缺了 X-Visitor-Id，同一浏览器的文件工具会落到 IP 回退口径，
    // 与 JSON 工具的访客统计对不上。
    //
    // ⚠️ **不要**手动设置 Content-Type：
    // 浏览器需要自己补 multipart 的 boundary（见下方 send 处的说明）。
    const headers: Record<string, string> = {
      ...visitorHeaders(),
      ...options.headers,
    }
    for (const [name, value] of Object.entries(headers)) {
      xhr.setRequestHeader(name, value)
    }

    const signal = options.signal
    const onAbort = (): void => {
      xhr.abort()
    }
    if (signal) {
      if (signal.aborted) {
        reject(toCancelError())
        return
      }
      signal.addEventListener('abort', onAbort, { once: true })
    }
    const cleanup = (): void => {
      signal?.removeEventListener('abort', onAbort)
    }

    xhr.upload.onprogress = (event: ProgressEvent): void => {
      if (event.lengthComputable) {
        options.onUploadProgress?.(event.loaded, event.total)
      }
    }

    xhr.onload = (): void => {
      cleanup()
      const contentType = xhr.getResponseHeader('Content-Type') ?? ''

      if (contentType.includes('application/json')) {
        // 错误路径：后端返回 JSON 信封。
        void readBlobText(xhr.response as Blob)
          .then((text: string) => {
            let envelope: Envelope<unknown>
            try {
              envelope = JSON.parse(text) as Envelope<unknown>
            } catch {
              reject(
                new ApiError(
                  xhr.status,
                  'INVALID_RESPONSE',
                  `unexpected response body (status ${xhr.status})`,
                ),
              )
              return
            }
            const payload = envelope.error
            reject(
              new ApiError(
                envelope.code || xhr.status,
                payload?.code ?? 'INTERNAL_ERROR',
                envelope.message || 'request failed',
                payload?.params ?? {},
                envelope.requestId,
              ),
            )
          })
          .catch(reject)
        return
      }

      if (xhr.status < 200 || xhr.status >= 300) {
        reject(new ApiError(xhr.status, 'INTERNAL_ERROR', `request failed (status ${xhr.status})`))
        return
      }

      resolve({
        blob: xhr.response as Blob,
        filename: filenameFromDisposition(xhr.getResponseHeader('Content-Disposition')),
        meta: metaFromHeaders(xhr),
      })
    }

    xhr.onerror = (): void => {
      cleanup()
      reject(new ApiError(0, 'NETWORK_ERROR', 'network error'))
    }
    xhr.ontimeout = (): void => {
      cleanup()
      reject(new ApiError(0, 'TIMEOUT', 'request timeout'))
    }
    xhr.onabort = (): void => {
      cleanup()
      reject(toCancelError())
    }

    // ⚠️ **不要**手动设置 Content-Type：
    // 浏览器需要自己补 multipart 的 boundary。
    xhr.send(form)
  })
}

/**
 * 读取 Blob 的文本内容。
 *
 * 用 `FileReader` 而不是 `blob.text()`：
 * 后者的可用性取决于宿主环境的 Blob 实现
 * （jsdom 就**没有**实现 `text()`），而 FileReader 是普遍可用的。
 */
function readBlobText(blob: Blob): Promise<string> {
  return new Promise((resolve, reject) => {
    const reader = new FileReader()
    reader.onload = () => {
      resolve(typeof reader.result === 'string' ? reader.result : '')
    }
    reader.onerror = () => {
      reject(reader.error ?? new Error('failed to read blob'))
    }
    reader.readAsText(blob)
  })
}

/** 从 Content-Disposition 响应头解析文件名。 */
function filenameFromDisposition(header: string | null): string {
  if (!header) {
    return ''
  }
  const utf8 = /filename\*=UTF-8''([^;]+)/i.exec(header)
  if (utf8?.[1]) {
    try {
      return decodeURIComponent(utf8[1].trim())
    } catch {
      // 编码损坏时退回 ASCII 文件名。
    }
  }
  const ascii = /filename="([^"]*)"/i.exec(header)
  return ascii?.[1] ?? ''
}

/** 从响应头构造元信息。 */
function metaFromHeaders(headers: XMLHttpRequest): Meta {
  const num = (name: string): number => {
    const raw = headers.getResponseHeader(name)
    const value = raw ? Number(raw) : Number.NaN
    return Number.isFinite(value) ? value : 0
  }
  return {
    durationMs: num('X-Duration-Ms'),
    inputBytes: num('X-Input-Bytes'),
    outputBytes: num('X-Output-Bytes'),
    warnings: parseWarningsHeader(headers.getResponseHeader('X-Warnings')),
  }
}

/** 解析 `X-Warnings` 响应头。 */
function parseWarningsHeader(raw: string | null): Warning[] {
  if (!raw) {
    return []
  }
  try {
    const parsed = JSON.parse(raw) as unknown
    if (Array.isArray(parsed)) {
      return parsed.filter((w): w is Warning => typeof w === 'object' && w !== null && 'code' in w)
    }
  } catch {
    // 响应头损坏时忽略：警告不影响结果可用性。
  }
  return []
}

/** 提取警告码列表。 */
export function warningCodes(warnings: Warning[] | undefined): string[] {
  if (!warnings) {
    return []
  }
  return warnings.map((w) => w.code)
}
