<script setup lang="ts">
/**
 * 证书详情（**单区**组件）。
 *
 * 一张证书的字段很多；全塞进一个页面会让人找不到重点。
 * 因此本组件按 `section` **只渲染一个区**：
 *
 * - `summary` —— 摘要：状态 / 剩余天数 / 公钥 / 签名算法 / CA / 自签名 +
 *   有效期进度条 + 主体 / 签发者 / 有效期区间 / SHA-256 指纹
 * - `names` —— 名称与用途：主体与签发者的 RDN、SAN / KeyUsage / EKU
 * - `identifiers` —— 标识与指纹：序列号、签名算法 OID、名称哈希、
 *   SKID / AKID、全部指纹、证书策略
 * - `publicKey` —— 公钥：摘要、模数 / 指数 / 曲线点、SPKI
 * - `extensions` —— 扩展：关键扩展 + 全部扩展
 * - `pem` —— 证书PEM
 *
 * 页签由外层决定（`cert-parse` 用 `ResultPanel` 的页签，
 * 证书链的详情弹窗用 `CertDetailTabs`），本组件只管内容。
 *
 * 只依赖 `CertificateInfo` 这类共享类型，不认识任何具体工具；
 * 文案走共享命名空间 `tools.common.cert.*`。
 */
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'

import CopyButton from '@/components/tool/CopyButton.vue'
import CertExtensions from '@/components/tool/CertExtensions.vue'
import DataTable, { type DataTableColumn, type DataTableRow } from '@/components/tool/DataTable.vue'
import KeyValueTable, { type KeyValueRow } from '@/components/tool/KeyValueTable.vue'
import StatGrid, { type StatGridItem } from '@/components/tool/StatGrid.vue'
import ValidityTrack from '@/components/tool/ValidityTrack.vue'
import {
  displayVersion,
  durationDays,
  extKeyUsageEntries,
  formatDateTime,
  formatDays,
  keyUsageEntries,
  safetyLevel,
  safetyLevelColor,
  toList,
  validityLevel,
  validityPercent,
} from '@/tools/certificates/certDetail'
import type {
  CertificateFingerprint,
  CertificateInfo,
  CertificateValidity,
  PublicKeyDetail,
} from '@/types/certificate'

/** 可渲染的区。 */
export type CertDetailSection =
  | 'summary'
  | 'names'
  | 'identifiers'
  | 'publicKey'
  | 'extensions'
  | 'pem'

const props = withDefaults(
  defineProps<{
    /** 证书元信息。 */
    info: CertificateInfo
    /** 有效性判定。 */
    validity: CertificateValidity
    /** 要渲染哪个区。 */
    section: CertDetailSection
    /** 指纹列表；不给时不渲染指纹相关行。 */
    fingerprints?: CertificateFingerprint[]
    /** 公钥展开视图；不给时不渲染公钥区。 */
    publicKey?: PublicKeyDetail | null
    /** 证书 PEM；给出时提供复制入口。 */
    pem?: string
  }>(),
  { fingerprints: () => [], publicKey: null, pem: '' },
)

const { t, te, locale } = useI18n()

/** 公钥明细是否展开。 */
const publicKeyExpanded = ref(false)

/** 本地化标签；缺词条时回落到原始短名。 */
function label(namespace: string, name: string): string {
  const key = `tools.common.cert.${namespace}.${name}`
  return te(key) ? t(key) : name
}

/** 格式化时间。 */
function formatTime(iso: string): string {
  return formatDateTime(iso, locale.value)
}

/** 有效期比例。 */
const percent = computed(() =>
  validityPercent(props.info.notBefore, props.info.notAfter, props.validity.daysRemaining),
)

/** 有效期的语义级别。 */
const validityTone = computed(() => validityLevel(props.validity.status))

/** 剩余天数的紧急度。 */
const safety = computed(() => safetyLevel(props.validity.daysRemaining))

/** SHA-256 指纹（浏览器证书查看器把它放在最显眼的位置）。 */
const sha256Fingerprint = computed(() =>
  props.fingerprints.find((fp) => fp.algorithm.toLowerCase() === 'sha256')?.value ?? '',
)

/** 公钥摘要：算法 + 位数 + 曲线。 */
const publicKeySummary = computed(() => {
  const detail = props.publicKey ?? props.info.publicKey
  if (!detail) {
    return ''
  }
  const parts = [detail.algorithm]
  if (detail.bits > 0) {
    parts.push(`${detail.bits} ${t('tools.common.cert.fields.bits')}`)
  }
  if (detail.curve) {
    parts.push(detail.curve)
  }
  return parts.join(' · ')
})

/** 摘要区的状态卡片：只放**短值**。 */
const summaryCards = computed<StatGridItem[]>(() => {
  const info = props.info
  return [
    {
      label: t('tools.common.cert.fields.status'),
      value: label('status', props.validity.status),
      level: validityTone.value,
    },
    {
      label: t('tools.common.cert.fields.daysRemaining'),
      value: `${formatDays(props.validity.daysRemaining)} ${t('tools.common.cert.units.days')}`,
      level: safetyLevelColor(safety.value),
    },
    {
      label: t('tools.common.cert.fields.publicKey'),
      value: publicKeySummary.value,
    },
    {
      label: t('tools.common.cert.fields.signatureAlgorithm'),
      value: info.signatureAlgorithm,
    },
    {
      label: t('tools.common.cert.fields.isCa'),
      value: info.isCa
        ? t('tools.common.cert.status.ca')
        : t('tools.common.cert.status.notCa'),
      level: info.isCa ? ('warning' as const) : undefined,
    },
    {
      label: t('tools.common.cert.fields.selfSigned'),
      value: info.selfSigned
        ? t('common.states.yes')
        : t('common.states.no'),
      level: info.selfSigned ? ('warning' as const) : undefined,
    },
  ]
})

/** 摘要区的长值行：主体、签发者、有效期、指纹。 */
const summaryRows = computed<KeyValueRow[]>(() => {
  const info = props.info
  const rows: KeyValueRow[] = [
    { label: t('tools.common.cert.fields.subject'), value: info.subjectText },
    { label: t('tools.common.cert.fields.issuer'), value: info.issuerText },
    {
      label: t('tools.common.cert.fields.validityPeriod'),
      value: `${formatTime(info.notBefore)} → ${formatTime(info.notAfter)}`,
      hint: `${formatDays(durationDays(info.notBefore, info.notAfter))} ${t('tools.common.cert.units.days')}`,
    },
  ]
  if (sha256Fingerprint.value !== '') {
    rows.push({
      label: t('tools.common.cert.fields.sha256Fingerprint'),
      value: sha256Fingerprint.value,
    })
  }
  return rows
})

/** 标识与指纹区的表。 */
const identityRows = computed<KeyValueRow[]>(() => {
  const info = props.info
  const rows: KeyValueRow[] = [
    { label: t('tools.common.cert.fields.version'), value: displayVersion(info.version) },
    { label: t('tools.common.cert.fields.serial'), value: info.serial },
    { label: t('tools.common.cert.fields.signatureAlgorithmOid'), value: info.signatureAlgorithmOid },
    { label: t('tools.common.cert.fields.subjectHash'), value: info.subjectHash },
    { label: t('tools.common.cert.fields.issuerHash'), value: info.issuerHash },
  ]
  if (info.isCa && info.pathLen >= 0) {
    rows.push({
      label: t('tools.common.cert.fields.pathLen'),
      value: String(info.pathLen),
    })
  }
  return rows
})

/** 主体 RDN 表。 */
const subjectRows = computed<KeyValueRow[]>(() =>
  toList(props.info.subject).map((entry) => ({ label: entry.field, value: entry.value })),
)

/** 签发者 RDN 表。 */
const issuerRows = computed<KeyValueRow[]>(() =>
  toList(props.info.issuer).map((entry) => ({ label: entry.field, value: entry.value })),
)

/** 公钥摘要表。 */
const publicKeyRows = computed<KeyValueRow[]>(() => {
  const detail = props.publicKey
  if (!detail) {
    return []
  }
  const rows: KeyValueRow[] = [
    { label: t('tools.common.cert.fields.algorithm'), value: detail.algorithm },
  ]
  if (detail.bits > 0) {
    rows.push({ label: t('tools.common.cert.fields.bits'), value: String(detail.bits) })
  }
  if (detail.curve) {
    rows.push({ label: t('tools.common.cert.fields.curve'), value: detail.curve })
  }
  rows.push({
    label: t('tools.common.cert.fields.publicKeyFingerprint'),
    value: detail.fingerprint,
  })
  return rows
})

/** 公钥明细（展开后）。 */
const publicKeyDetailRows = computed<KeyValueRow[]>(() => {
  const detail = props.publicKey
  if (!detail) {
    return []
  }
  const rows: KeyValueRow[] = []
  if (detail.modulus) {
    rows.push({ label: t('tools.common.cert.fields.modulus'), value: detail.modulus })
  }
  if (detail.exponent) {
    rows.push({ label: t('tools.common.cert.fields.exponent'), value: detail.exponent })
  }
  if (detail.x) {
    rows.push({ label: t('tools.common.cert.fields.pointX'), value: detail.x })
  }
  if (detail.y) {
    rows.push({ label: t('tools.common.cert.fields.pointY'), value: detail.y })
  }
  if (detail.spkiHex) {
    rows.push({ label: t('tools.common.cert.fields.spki'), value: detail.spkiHex })
  }
  return rows
})

/** 主体备用名表格列。 */
const sanColumns = computed<DataTableColumn[]>(() => [
  { key: 'type', label: t('tools.common.cert.fields.sanType') },
  { key: 'value', label: t('tools.common.cert.fields.sanValue'), mono: true },
])

/** 主体备用名表格行。 */
const sanRows = computed<DataTableRow[]>(() =>
  toList(props.info.san).map((entry, index) => {
    const at = entry.indexOf(':')
    return {
      key: `${entry}-${index}`,
      cells:
        at > 0
          ? { type: entry.slice(0, at), value: entry.slice(at + 1) }
          : { type: '', value: entry },
    }
  }),
)

/**
 * 密钥用途表格列。
 *
 * 只有一列：用途与位掩码合并成「数字签名（0x80）」，
 * 拆成两列反而要来回对照。
 */
const kuColumns = computed<DataTableColumn[]>(() => [
  { key: 'usage', label: t('tools.common.cert.fields.keyUsage') },
])

/** 密钥用途表格行。 */
const kuRows = computed<DataTableRow[]>(() =>
  keyUsageEntries(toList(props.info.keyUsage)).map((entry) => ({
    key: entry.name,
    cells: {
      usage: entry.value
        ? `${label('ku', entry.name)}（${entry.value}）`
        : label('ku', entry.name),
    },
  })),
)

/** 扩展密钥用途表格列。 */
const ekuColumns = computed<DataTableColumn[]>(() => [
  { key: 'name', label: t('tools.common.cert.fields.extKeyUsage') },
  { key: 'value', label: t('tools.common.cert.fields.oid'), mono: true },
])

/**
 * 扩展密钥用途表格行。
 *
 * 名字缺失时（上游对象库与其补齐表都没有这个 OID）名字列留「-」，
 * 由右侧 OID 列给出权威标识；不把同一串数字在相邻两列各写一遍。
 */
const ekuRows = computed<DataTableRow[]>(() =>
  extKeyUsageEntries(toList(props.info.extendedKeyUsage)).map((entry, index) => {
    // 名字缺失时留空交给单元格渲染「-」：OID 由右侧列给出，
    // 同一串数字在相邻两列各显示一遍只会让人以为是两个字段。
    const name = entry.name ? label('eku', entry.name) : ''
    return {
      key: entry.name || `eku-${index}`,
      cells: { name: name || '-', value: entry.value || '-' },
    }
  }),
)

/** 标识符表。 */
const identifierRows = computed<KeyValueRow[]>(() => {
  const rows: KeyValueRow[] = []
  if (props.info.subjectKeyId) {
    rows.push({
      label: t('tools.common.cert.fields.subjectKeyId'),
      value: props.info.subjectKeyId,
    })
  }
  if (props.info.authorityKeyId) {
    rows.push({
      label: t('tools.common.cert.fields.authorityKeyId'),
      value: props.info.authorityKeyId,
    })
  }
  return rows
})

/** 指纹表格列。 */
const fingerprintColumns = computed<DataTableColumn[]>(() => [
  { key: 'algorithm', label: t('tools.common.cert.fields.algorithm'), mono: true },
  { key: 'value', label: t('tools.common.cert.fields.fingerprint'), mono: true },
])

/** 指纹表格行。 */
const fingerprintRows = computed<DataTableRow[]>(() =>
  props.fingerprints.map((fp) => ({
    key: fp.algorithm,
    cells: { algorithm: fp.algorithm, value: fp.value },
  })),
)

</script>

<template>
  <div class="cert-detail">
    <!-- 摘要：只给「状态 + 谁签的 + 什么时候失效 + 指纹」 -->
    <template v-if="section === 'summary'">
      <StatGrid :items="summaryCards" />
      <ValidityTrack
        class="cert-detail__track"
        :percent="percent"
        :level="validityTone === 'success' ? 'success' : validityTone === 'warning' ? 'warning' : 'danger'"
        :start="formatTime(info.notBefore)"
        :end="formatTime(info.notAfter)"
      />
      <KeyValueTable :rows="summaryRows" />
    </template>

    <!-- 名称与用途：主体 / 签发者 / SAN / KU / EKU -->
    <template v-else-if="section === 'names'">
      <section class="cert-detail__section">
        <h3 class="cert-detail__title">
          {{ t('tools.common.cert.sections.names') }}
        </h3>
        <div class="cert-detail__names">
          <div class="cert-detail__name">
            <h4 class="cert-detail__subtitle">
              {{ t('tools.common.cert.fields.subject') }}
            </h4>
            <p class="cert-detail__dn">
              {{ info.subjectText }}
            </p>
            <KeyValueTable :rows="subjectRows" />
          </div>
          <div class="cert-detail__name">
            <h4 class="cert-detail__subtitle">
              {{ t('tools.common.cert.fields.issuer') }}
            </h4>
            <p class="cert-detail__dn">
              {{ info.issuerText }}
            </p>
            <KeyValueTable :rows="issuerRows" />
          </div>
        </div>
      </section>

      <section
        v-if="sanRows.length > 0 || kuRows.length > 0 || ekuRows.length > 0"
        class="cert-detail__section"
      >
        <h3 class="cert-detail__title">
          {{ t('tools.common.cert.sections.usages') }}
        </h3>
        <DataTable
          v-if="sanRows.length > 0"
          class="cert-detail__table"
          :columns="sanColumns"
          :rows="sanRows"
          :copy-column="'value'"
        />
        <DataTable
          v-if="kuRows.length > 0"
          class="cert-detail__table"
          :columns="kuColumns"
          :rows="kuRows"
          :copy-column="'name'"
        />
        <DataTable
          v-if="ekuRows.length > 0"
          class="cert-detail__table"
          :columns="ekuColumns"
          :rows="ekuRows"
          :copy-column="'value'"
        />
      </section>
    </template>

    <!-- 标识与指纹：序列号 / 哈希 / SKID / AKID / 指纹 / 策略 -->
    <template v-else-if="section === 'identifiers'">
      <section class="cert-detail__section">
        <h3 class="cert-detail__title">
          {{ t('tools.common.cert.sections.identity') }}
        </h3>
        <KeyValueTable :rows="identityRows" />
      </section>

      <section
        v-if="identifierRows.length > 0 || fingerprintRows.length > 0"
        class="cert-detail__section"
      >
        <h3 class="cert-detail__title">
          {{ t('tools.common.cert.sections.identifiers') }}
        </h3>
        <KeyValueTable :rows="identifierRows" />
        <DataTable
          v-if="fingerprintRows.length > 0"
          class="cert-detail__table"
          :columns="fingerprintColumns"
          :rows="fingerprintRows"
          :copy-column="'value'"
        />
      </section>
    </template>

    <!-- 公钥 -->
    <template v-else-if="section === 'publicKey'">
      <section
        v-if="publicKey"
        class="cert-detail__section"
      >
        <KeyValueTable :rows="publicKeyRows" />
        <button
          type="button"
          class="cert-detail__toggle"
          :aria-expanded="publicKeyExpanded"
          @click="publicKeyExpanded = !publicKeyExpanded"
        >
          {{ publicKeyExpanded ? t('tools.common.cert.actions.collapse') : t('tools.common.cert.actions.expand') }}
        </button>
        <template v-if="publicKeyExpanded">
          <KeyValueTable
            class="cert-detail__extra"
            :rows="publicKeyDetailRows"
          />
          <div class="cert-detail__pem">
            <div class="cert-detail__pem-head">
              <span class="cert-detail__pem-label">PEM</span>
              <CopyButton :text="publicKey.pem" />
            </div>
            <pre class="cert-detail__pem-body"><code>{{ publicKey.pem }}</code></pre>
          </div>
        </template>
      </section>
    </template>

    <!-- 扩展 -->
    <template v-else-if="section === 'extensions'">
      <CertExtensions :extensions="toList(info.extensions)" />
    </template>

    <!-- 证书PEM -->
    <template v-else-if="section === 'pem'">
      <div class="cert-detail__pem">
        <div class="cert-detail__pem-head">
          <span class="cert-detail__pem-label">PEM</span>
          <CopyButton
            :text="pem"
            :label="t('tools.common.cert.actions.copyPem')"
          />
        </div>
        <pre class="cert-detail__pem-body"><code>{{ pem }}</code></pre>
      </div>
    </template>
  </div>
</template>

<style scoped>
.cert-detail {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-5);
}

.cert-detail__section {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
}

.cert-detail__title {
  margin: 0;
  font-size: var(--tb-font-sm);
  font-weight: 600;
  color: var(--tb-text-secondary);
}

.cert-detail__subtitle {
  margin: 0;
  font-size: var(--tb-font-xs);
  font-weight: 600;
  color: var(--tb-text-tertiary);
}

.cert-detail__names {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(18rem, 1fr));
  gap: var(--tb-space-3);
}

.cert-detail__name {
  display: flex;
  flex-direction: column;
  gap: var(--tb-space-2);
  min-width: 0;
}

.cert-detail__dn {
  margin: 0;
  overflow-wrap: anywhere;
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-2xs);
  color: var(--tb-text-secondary);
}

.cert-detail__track {
  margin-top: var(--tb-space-1);
}

.cert-detail__toggle {
  align-self: flex-start;
  padding: 0;
  font-size: var(--tb-font-xs);
  color: var(--tb-primary);
  cursor: pointer;
  background: none;
  border: none;
}

.cert-detail__extra {
  margin-top: var(--tb-space-1);
}

.cert-detail__table {
  margin-top: var(--tb-space-2);
}

.cert-detail__pem {
  margin-top: var(--tb-space-2);
}

.cert-detail__pem-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: var(--tb-space-2);
  margin-bottom: var(--tb-space-1);
}

.cert-detail__pem-label {
  font-size: var(--tb-font-xs);
  color: var(--tb-text-tertiary);
}

.cert-detail__pem-body {
  margin: 0;
  padding: var(--tb-space-3);
  max-height: 260px;
  overflow: auto;
  font-family: var(--tb-font-mono);
  font-size: var(--tb-font-2xs);
  color: var(--tb-text);
  white-space: pre-wrap;
  word-break: break-all;
  background: var(--tb-bg-sunken);
  border-radius: var(--tb-radius-control);
}
</style>
