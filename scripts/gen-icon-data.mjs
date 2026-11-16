/**
 * 生成前端图标数据（Iconify 离线集合裁剪）。
 *
 * 为什么需要它：Iconify 全量图标 JSON 约 2 MB，直接引入会击穿
 * 前端体积预算（初始 JS gzip < 250 KB）。本脚本只抽取**代码里真正用到的**
 * 图标，连同其 alias 依赖一起写出，产物是 `frontend/src/icons/icon-data.json`。
 *
 * 用法：`node scripts/gen-icon-data.mjs`（`pnpm build` 前会自动执行）
 *
 * 校验：引用的图标名在图标集中不存在时直接**失败**，避免线上渲染空白图标。
 */
import { createRequire } from 'node:module'
import { readFileSync, writeFileSync, readdirSync, statSync } from 'node:fs'
import { join, dirname, resolve } from 'node:path'
import { fileURLToPath } from 'node:url'

const here = dirname(fileURLToPath(import.meta.url))
const repoRoot = resolve(here, '..')
const frontendRoot = join(repoRoot, 'frontend')
const srcRoot = join(frontendRoot, 'src')
const outFile = join(srcRoot, 'icons', 'icon-data.json')

/** 图标集前缀 → 依赖包名。 */
const COLLECTIONS = {
  lucide: '@iconify-json/lucide',
  tabler: '@iconify-json/tabler',
}

const require = createRequire(join(frontendRoot, 'package.json'))

/** 递归列出源码文件（只扫会写图标名的后缀）。 */
function listSourceFiles(dir) {
  const out = []
  for (const entry of readdirSync(dir)) {
    const full = join(dir, entry)
    if (statSync(full).isDirectory()) {
      out.push(...listSourceFiles(full))
    } else if (/\.(ts|vue)$/.test(entry)) {
      out.push(full)
    }
  }
  return out
}

/** 收集源码里出现的 `图标集:图标名`。 */
function collectUsedIcons() {
  const used = new Set()
  const pattern = /\b(lucide|tabler):[a-z0-9][a-z0-9-]*\b/g
  for (const file of listSourceFiles(srcRoot)) {
    const text = readFileSync(file, 'utf8')
    for (const match of text.matchAll(pattern)) {
      used.add(match[0])
    }
  }
  return used
}

/**
 * 裁剪一个图标集。
 *
 * @param {string} prefix 图标集前缀
 * @param {string[]} names 该集合内要用到的图标名
 * @param {string[]} missing 收集不存在的图标名
 */
function sliceCollection(prefix, names, missing) {
  const pkg = require(`${COLLECTIONS[prefix]}/icons.json`)
  const icons = {}
  const aliases = {}

  for (const name of names) {
    if (pkg.icons[name]) {
      icons[name] = pkg.icons[name]
      continue
    }
    const alias = pkg.aliases?.[name]
    if (!alias) {
      missing.push(`${prefix}:${name}`)
      continue
    }
    aliases[name] = alias
    // alias 依赖父图标，父图标必须一并带上
    const parent = alias.parent
    if (parent && !icons[parent]) {
      if (!pkg.icons[parent]) {
        missing.push(`${prefix}:${parent}`)
        continue
      }
      icons[parent] = pkg.icons[parent]
    }
  }

  return {
    prefix,
    width: pkg.width ?? 24,
    height: pkg.height ?? 24,
    icons,
    aliases,
  }
}

function main() {
  const used = collectUsedIcons()
  if (used.size === 0) {
    throw new Error('没有扫描到任何图标名')
  }

  const byPrefix = new Map()
  for (const full of used) {
    const [prefix, name] = full.split(':')
    if (!byPrefix.has(prefix)) {
      byPrefix.set(prefix, [])
    }
    byPrefix.get(prefix).push(name)
  }

  const unknownPrefix = [...byPrefix.keys()].filter((p) => !(p in COLLECTIONS))
  if (unknownPrefix.length > 0) {
    throw new Error(`未登记的图标集：${unknownPrefix.join('、')}`)
  }

  const output = {}
  const missing = []
  for (const [prefix, names] of byPrefix) {
    output[prefix] = sliceCollection(prefix, [...new Set(names)].sort(), missing)
  }

  if (missing.length > 0) {
    throw new Error(`以下图标在图标集中不存在：\n  ${missing.join('\n  ')}`)
  }

  writeFileSync(outFile, `${JSON.stringify(output, null, 2)}\n`, 'utf8')

  const counts = [...byPrefix.entries()].map(([p, n]) => `${p}:${n.length}`).join(' / ')
  const bytes = statSync(outFile).size
  console.log(`✅ 图标数据已生成：${counts}（${(bytes / 1024).toFixed(1)} KB）`)
}

main()
