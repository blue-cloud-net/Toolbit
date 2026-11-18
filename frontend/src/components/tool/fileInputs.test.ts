/** P2029：文件选择逆序完成，以及清空、重置和卸载。 */
import { flushPromises, mount } from '@vue/test-utils'
import { describe, expect, it, vi } from 'vitest'

import Base64FileInput from '@/components/tool/Base64FileInput.vue'
import FileTextInput from '@/components/tool/FileTextInput.vue'
import { i18n } from '@/i18n'

function deferred<T>() {
  let resolve!: (value: T) => void
  const promise = new Promise<T>((done) => { resolve = done })
  return { promise, resolve }
}

const uploadStub = {
  name: 'ElUpload', props: ['onChange'], template: '<div />',
}
const global = { plugins: [i18n], stubs: { ElUpload: uploadStub } }

describe('文件输入的过期结果', () => {
  it('文本文件最后一次选择优先，外部清空后旧读取不回填', async () => {
    const wrapper = mount(FileTextInput, { props: { modelValue: '' }, global })
    const onChange = wrapper.getComponent(uploadStub).props('onChange') as (file: { raw: File }) => void
    const a = deferred<string>()
    const b = deferred<string>()
    const fileA = new File(['a'], 'a.txt')
    const fileB = new File(['b'], 'b.txt')
    Object.defineProperty(fileA, 'text', { value: () => a.promise })
    Object.defineProperty(fileB, 'text', { value: () => b.promise, configurable: true })
    onChange({ raw: fileA })
    onChange({ raw: fileB })
    b.resolve('B')
    await flushPromises()
    a.resolve('A')
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')).toEqual([['B']])
    const c = deferred<string>()
    Object.defineProperty(fileB, 'text', { value: () => c.promise, configurable: true })
    onChange({ raw: fileB })
    await wrapper.setProps({ modelValue: 'edited' })
    await wrapper.setProps({ modelValue: '' })
    c.resolve('stale')
    await flushPromises()
    expect(wrapper.emitted('update:modelValue')).toEqual([['B']])
    wrapper.unmount()
  })

  it.each(['cancel', 'unmount'])('二进制文件选择逆序完成及 %s 后不再回写', async (action) => {
    const loaded = vi.fn()
    const wrapper = mount(Base64FileInput, { props: { onLoaded: loaded }, global })
    const onChange = wrapper.getComponent(uploadStub).props('onChange') as (file: { raw: File }) => void
    const a = deferred<ArrayBuffer>()
    const b = deferred<ArrayBuffer>()
    const fileA = new File(['a'], 'a.bin')
    const fileB = new File(['b'], 'b.bin')
    Object.defineProperty(fileA, 'arrayBuffer', { value: () => a.promise })
    Object.defineProperty(fileB, 'arrayBuffer', { value: () => b.promise, configurable: true })
    onChange({ raw: fileA })
    onChange({ raw: fileB })
    b.resolve(new Uint8Array([66]).buffer)
    await flushPromises()
    a.resolve(new Uint8Array([65]).buffer)
    await flushPromises()
    expect(wrapper.emitted('loaded')).toEqual([[expect.objectContaining({ name: 'b.bin', base64: 'Qg==' })]])
    onChange({ raw: fileA })
    if (action === 'cancel') { wrapper.vm.cancelRead() } else { wrapper.unmount() }
    await flushPromises()
    expect(loaded).toHaveBeenCalledTimes(1)
    if (action === 'cancel') { wrapper.unmount() }
  })
})
