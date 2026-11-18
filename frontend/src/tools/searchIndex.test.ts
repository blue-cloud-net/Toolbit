/** P3006：二十组实际工具任务，以及描述与多词匹配。 */
import { describe, expect, it } from 'vitest'

import { buildSearchIndex, searchIndex } from '@/tools/searchIndex'

const tasks = [
  ['证书还有多久过期', 'cert-parse'],
  ['证书 生成', 'cert-gen'],
  ['抓取 证书链', 'cert-chain-fetch'],
  ['吊销 查询', 'revocation-check'],
  ['密钥 配对', 'key-match'],
  ['密码 复杂度', 'password-policy'],
  ['URL参数', 'url-codec'],
  ['二维码 识别', 'qr-code'],
  ['网段 展开', 'cidr-calc'],
  ['压缩包 检视', 'archive-inspect'],
  ['Certificate', 'cert-parse'],
  ['PKCS12', 'pfx-pack'],
  ['SSH', 'ssh-keygen'],
  ['Base64', 'base64'],
  ['JavaScript', 'js-format'],
  ['Markdown', 'markdown-convert'],
  ['Docker', 'docker-compose-gen'],
  ['Protobuf', 'protobuf-decoder'],
  ['Cron', 'crontab-generator'],
  ['Snowflake', 'id-generator'],
] as const
const index = buildSearchIndex(tasks.map(([, slug]) => slug))

describe('共享任务搜索', () => {
  it.each(tasks)('%s 命中 %s', (query, slug) => {
    expect(searchIndex(index, query).map((hit) => hit.slug)).toContain(slug)
  })

  it('不在可见目录提供的索引里加入禁用工具', () => {
    const visible = buildSearchIndex(['base64'])
    expect(searchIndex(visible, 'certificate')).toEqual([])
  })

  it('多词查询要求全部命中', () => {
    expect(searchIndex(index, '证书 不存在的任务词')).toEqual([])
  })
})
