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
 *
 * 「引用」只统计**代码**里的字符串字面量：注释与文档字符串里提到的图标名
 * （例如注释里举例 `lucide:fingerprint`）不是引用，既不该打进产物，
 * 也不该参与任何校验。因此这里用 TypeScript 的词法扫描器与 Vue 的 SFC
 * 解析器，而不是对源码做正则匹配。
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

/** TypeScript 词法扫描器：提取字符串字面量（跳过注释与空白）。 */
const ts = require('typescript')

/** Vue SFC 解析器：拆出 `<script>` 与模板 AST。 */
const { parse: parseSfc } = require('vue/compiler-sfc')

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

/**
 * 取一段文本里出现的 `图标集:图标名`。
 *
 * @param {string} text 文本
 * @returns {string[]} 图标名
 */
function matchIconNames(text) {
  return [...text.matchAll(/\b(?:lucide|tabler):[a-z0-9][a-z0-9-]*\b/g)].map((m) => m[0])
}

/**
 * 从 TS / JS 源码里提取字符串字面量中的图标名。
 *
 * 用 TypeScript 的词法扫描器并跳过 trivia（注释与空白）：
 * 注释里出现的图标名不是引用，正则直接扫源码做不到这一点。
 *
 * @param {string} text 源码
 * @returns {string[]} 图标名
 */
function scanTsCode(text) {
  const scanner = ts.createScanner(ts.ScriptTarget.Latest, true, ts.LanguageVariant.Standard, text)
  const names = []
  for (let kind = scanner.scan(); kind !== ts.SyntaxKind.EndOfFileToken; kind = scanner.scan()) {
    const isLiteral =
      kind === ts.SyntaxKind.StringLiteral ||
      kind === ts.SyntaxKind.NoSubstitutionTemplateLiteral ||
      kind === ts.SyntaxKind.TemplateHead ||
      kind === ts.SyntaxKind.TemplateMiddle ||
      kind === ts.SyntaxKind.TemplateTail
    if (!isLiteral) {
      continue
    }
    names.push(...matchIconNames(scanner.getTokenText()))
  }
  return names
}

/** Vue 模板 AST 节点类型（compiler-dom 的 `NodeTypes`）。 */
const NODE_ELEMENT = 1
const NODE_INTERPOLATION = 5

/** Vue 模板属性类型（compiler-dom 的 `NodeTypes`）。 */
const PROP_ATTRIBUTE = 6
const PROP_DIRECTIVE = 7

/**
 * 遍历 Vue 模板 AST，收集图标名。
 *
 * 两个来源：静态属性值（`name="lucide:search"`）与
 * 绑定表达式 / 插值里的字符串字面量（`:name="ok ? 'a:1' : 'a:2'"`）。
 *
 * @param {object} node AST 节点
 * @param {string[]} names 收集结果（原地追加）
 */
function scanTemplateAst(node, names) {
  if (!node) {
    return
  }
  if (node.type === NODE_ELEMENT) {
    for (const prop of node.props ?? []) {
      if (prop.type === PROP_ATTRIBUTE && prop.value?.content) {
        names.push(...matchIconNames(prop.value.content))
      } else if (prop.type === PROP_DIRECTIVE && prop.exp?.content) {
        names.push(...scanTsCode(prop.exp.content))
      }
    }
  } else if (node.type === NODE_INTERPOLATION && node.content?.content) {
    names.push(...scanTsCode(node.content.content))
  }
  for (const child of node.children ?? []) {
    scanTemplateAst(child, names)
  }
}

/**
 * 收集一个 `.vue` 文件里引用的图标名。
 *
 * @param {string} file 文件路径
 * @param {string} text 文件内容
 * @returns {string[]} 图标名
 */
function scanVueFile(file, text) {
  const names = []
  const { descriptor } = parseSfc(text, { filename: file })
  if (descriptor.script) {
    names.push(...scanTsCode(descriptor.script.content))
  }
  if (descriptor.scriptSetup) {
    names.push(...scanTsCode(descriptor.scriptSetup.content))
  }
  if (descriptor.template?.ast) {
    scanTemplateAst(descriptor.template.ast, names)
  }
  return names
}

/**
 * 收集源码里**真正引用**的 `图标集:图标名`。
 *
 * 注释与文档字符串里的图标名不算引用。
 *
 * @returns {Set<string>} 图标名集合
 */
function collectUsedIcons() {
  const used = new Set()
  for (const file of listSourceFiles(srcRoot)) {
    const text = readFileSync(file, 'utf8')
    const names = file.endsWith('.vue') ? scanVueFile(file, text) : scanTsCode(text)
    for (const name of names) {
      used.add(name)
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
