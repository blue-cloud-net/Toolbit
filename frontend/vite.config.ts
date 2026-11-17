import { execFileSync } from 'node:child_process'
import { fileURLToPath, URL } from 'node:url'

import vue from '@vitejs/plugin-vue'
import unocss from 'unocss/vite'
import { defineConfig } from 'vite'
import type { Plugin } from 'vite'
import Components from 'unplugin-vue-components/vite'
import { ElementPlusResolver } from 'unplugin-vue-components/resolvers'

/**
 * 工具组件按 `tools/<category>/<slug>/` 拆成独立 chunk，
 * 同时对齐「单工具 chunk < 40 KB（gzip）」的体积预算。
 */
const TOOL_CHUNK_RE = /\/src\/tools\/[a-z0-9-]+\/([a-z0-9-]+)\//

/**
 * 静态共享词条：`locales/<lang>/{common,home,toolCommon,toolMeta,errors}.json`。
 *
 * 这些文件被 `i18n/index.ts` 静态装配，**所有**工具与页面共用。
 * 不显式分组时，rolldown 会把它们并进「第一个引用它们的工具 chunk」——
 * 那个 chunk 其实是共享块，却被算进「单工具 chunk < 40 KB」的预算里。
 *
 * 单独分组后：共享词条进 `locales` 块，工具 chunk 只装工具自身的代码。
 * per-tool 词条（`locales/<lang>/tools/<slug>.json`）**不**匹配本式，
 * 它们由各工具的 `index.ts` 引入，仍留在各自的工具 chunk 里。
 */
const SHARED_LOCALE_RE = /\/src\/locales\/[^/]+\/(common|home|toolCommon|toolMeta|errors)\.json$/

/**
 * 开发模式代理的后端地址。
 *
 * 默认指向本机 30234（与后端默认监听端口一致）；
 * 指向别处时用 `TOOLBIT_API_TARGET` 覆盖。
 */
const API_TARGET = process.env.TOOLBIT_API_TARGET ?? 'http://127.0.0.1:30234'

/**
 * 图标数据生成插件。
 *
 * 离线图标集合（`src/icons/icon-data.json`）由 `scripts/gen-icon-data.mjs`
 * 从源码里**真正引用**的图标名裁剪而来，因此必须在读产物**之前**生成。
 *
 * 挂在 `configResolved` 上：它早于依赖预扫描与模块转换，
 * 于是 `dev`（vite）、`build`（vite build）与 `test`（vitest 复用同一份
 * `vite.config.ts`）**共用这一个触发点**，不必在 `package.json` 里
 * 为每个命令各挂一个 `pre*` 钩子。
 *
 * 单独执行：`pnpm gen:icons`。
 *
 * @returns Vite 插件
 */
function iconDataPlugin(): Plugin {
  const script = fileURLToPath(new URL('../scripts/gen-icon-data.mjs', import.meta.url))
  return {
    name: 'toolbit:icon-data',
    configResolved() {
      execFileSync(process.execPath, [script], { stdio: 'inherit' })
    },
  }
}

export default defineConfig({
  plugins: [
    iconDataPlugin(),
    vue(),
    unocss(),
    Components({
      dts: 'components.d.ts',
      resolvers: [ElementPlusResolver({ importStyle: 'css' })],
    }),
  ],
  resolve: {
    alias: {
      '@': fileURLToPath(new URL('./src', import.meta.url)),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: API_TARGET,
        changeOrigin: true,
        /*
         * 流式工具（`ssl-check`）走 WebSocket：`/api/v1/tools/<slug>/stream`。
         * 不开 `ws` 时升级请求不会转发，页面会一直停在「连接中」。
         */
        ws: true,
        /*
         * 浏览器发起的 POST 会带上 `Origin: http://127.0.0.1:5173`，
         * 而后端的 Origin 校验要求「Origin 的 host 与请求 Host 一致」。
         * 代理转发时 Host 已是目标地址，Origin 却是开发服务器地址，
         * 因此 POST 一律被判 `CROSS_ORIGIN_BLOCKED`。
         *
         * 这里把 Origin 一并改写成目标地址，与 `changeOrigin` 对齐。
         */
        headers: {
          Origin: API_TARGET,
        },
      },
    },
  },
  build: {
    target: 'es2022',
    sourcemap: false,
    chunkSizeWarningLimit: 512,
    rollupOptions: {
      output: {
        /*
         * 分组规则（rolldown 的 `advancedChunks`）。
         *
         * Vite 8 起底层换成 rolldown：`manualChunks` 只对**源码侧**的分组生效，
         * `node_modules` 里的模块仍会被并进「第一个引用它的工具 chunk」——
         * vue-i18n 的运行时（含消息编译器，约 45 KB gzip）因此被塞进
         * `tool-archive-inspect`，把该 chunk 顶到 56 KB（预算 40 KB）。
         *
         * 改用 `advancedChunks.groups` 显式声明分组：优先级高的先匹配，
         * 第三方库各自成块，工具 chunk 只装工具自身与共享组件。
         */
        advancedChunks: {
          groups: [
            {
              // chart.js 单独成块。
              //
              // chart.js 体积不小，若不显式分组，它会被并进 `vendor` 块——
              // 而 `vendor` 是**初始 JS** 的一部分，会直接把首屏体积顶爆预算。
              //
              // 优先级**必须高于** `vendor`（20）：分组表中**数字越大越优先**，
              // 否则 chart.js 会被 vendor 抢走。
              //
              // 只匹配 chart.js **本身**：若把 `StatsView.vue` 也放进本组，
              // 统计页的路由 chunk 会与图表库合并，进而被静态预加载，
              // 反而把 150 KB 塞进初始 JS。
              name: 'stats',
              test: (id: string) => /node_modules\/chart\.js/.test(id),
              priority: 35,
            },
            {
              // 工具组件按 `tools/<category>/<slug>/` 拆成独立 chunk。
              name: (id: string) => {
                const tool = TOOL_CHUNK_RE.exec(id)
                return tool ? `tool-${tool[1]}` : undefined
              },
              test: (id: string) => TOOL_CHUNK_RE.test(id),
              priority: 10,
            },            // 共享静态词条单独成块，避免被并进某个工具 chunk 而撑破单工具预算。
            { name: 'locales', test: SHARED_LOCALE_RE, priority: 40 },            { name: 'vue-i18n', test: /node_modules\/(vue-i18n|@intlify)/, priority: 30 },
            { name: 'element-plus', test: /node_modules\/element-plus/, priority: 30 },
            { name: 'vendor', test: /node_modules/, priority: 20 },
          ],
        },
      },
    },
  },
})
