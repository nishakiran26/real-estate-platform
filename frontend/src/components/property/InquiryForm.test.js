import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import InquiryForm from './InquiryForm.vue'

const BANDS = [
  { label: 'Below 60 Lakh', min: 0, max: 6000000 },
  { label: '60 Lakh', min: 6000000, max: 7000000 },
  { label: '1.5 Cr', min: 15000000, max: 20000000 },
  { label: '3 Cr and above', min: 30000000, max: 0 },
]
const createInquiry = vi.fn(() => Promise.resolve({ data: {} }))
vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))
vi.mock('@/services/api', () => ({
  authApi: {},
  customerApi: {},
  publicApi: {
    meta: () => Promise.resolve({ data: { budget_ranges: BANDS } }),
    createInquiry: (...a) => createInquiry(...a),
  },
}))

describe('InquiryForm', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    createInquiry.mockClear()
  })

  it('offers the budget options and sends the one picked', async () => {
    const wrapper = mount(InquiryForm, {
      props: { property: { id: 7, name: 'Green Valley Heights' } },
      global: { stubs: { RouterLink: { template: '<a><slot /></a>' } } },
    })
    await flushPromises()

    const select = wrapper.findAll('select').find((s) => s.text().includes('Select budget'))
    expect(select.findAll('option').map((o) => o.text())).toEqual(['Select budget', ...BANDS.map((b) => b.label)])

    await wrapper.find('input[type="text"], input[autocomplete="name"]').setValue('Asha Patil')
    await wrapper.find('input[type="tel"]').setValue('9811100001')
    await select.setValue('2')
    await wrapper.find('input[type="checkbox"]').setValue(true)
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(createInquiry).toHaveBeenCalledWith(
      expect.objectContaining({ budget: 15000000, budget_label: '1.5 Cr' }),
    )
  })
})
