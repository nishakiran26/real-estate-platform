import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import PreferencesView from './PreferencesView.vue'
import { useUiStore } from '@/stores/ui'

const api = vi.hoisted(() => ({
  preferences: vi.fn(),
  savePreferences: vi.fn(() => Promise.resolve({ data: {} })),
}))
vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))
vi.mock('@/services/api', () => ({
  authApi: {},
  publicApi: {
    meta: () =>
      Promise.resolve({
        data: {
          cities: [],
          localities: [],
          property_types: [],
          budget_ranges: [
            { label: 'Below 60 Lakh', min: 0, max: 6000000 },
            { label: '60 Lakh', min: 6000000, max: 7000000 },
            { label: '1 Cr', min: 10000000, max: 15000000 },
            { label: '3 Cr and above', min: 30000000, max: 0 },
          ],
        },
      }),
  },
  customerApi: {
    preferences: () => api.preferences(),
    savePreferences: (p) => api.savePreferences(p),
    notificationPreferences: () => Promise.resolve({ data: {} }),
  },
}))

const button = (wrapper, text) => wrapper.findAll('button').find((b) => b.text() === text)

async function open(stored) {
  api.preferences.mockResolvedValue({ data: stored })
  const wrapper = mount(PreferencesView)
  await flushPromises()
  return wrapper
}

describe('PreferencesView', () => {
  beforeEach(() => {
    setActivePinia(createPinia())
    api.savePreferences.mockClear()
  })

  it('with nothing saved, the form is open with Save preferences', async () => {
    const wrapper = await open({})
    expect(button(wrapper, 'Save preferences')).toBeTruthy()
    expect(button(wrapper, 'Change preferences')).toBeFalsy()
    expect(button(wrapper, 'Clear preferences')).toBeFalsy()
  })

  it('after saving, shows Change preferences, which opens the form again', async () => {
    const wrapper = await open({})
    await wrapper.find('input[type="checkbox"]').setValue(true)
    await wrapper.find('form').trigger('submit')
    await flushPromises()

    expect(api.savePreferences).toHaveBeenCalled()
    expect(button(wrapper, 'Save preferences')).toBeFalsy()
    expect(wrapper.find('fieldset.prefs-fields').attributes('disabled')).toBeDefined()
    expect(button(wrapper, 'Clear preferences')).toBeTruthy()

    await button(wrapper, 'Change preferences').trigger('click')
    expect(button(wrapper, 'Save preferences')).toBeTruthy()
    expect(wrapper.find('fieldset.prefs-fields').attributes('disabled')).toBeUndefined()
  })

  it('offers low and high budget as dropdowns, high never below low', async () => {
    const wrapper = await open({})
    const selects = wrapper.findAll('select')
    const low = selects.find((s) => s.text().includes('No minimum'))
    const high = selects.find((s) => s.text().includes('No maximum'))
    expect(low.findAll('option').map((o) => o.text())).toEqual(['No minimum', '60 Lakh', '1 Cr', '3 Cr'])

    await low.setValue('10000000')
    expect(high.findAll('option').map((o) => o.text())).toEqual(['No maximum', '1 Cr', '3 Cr'])
    await high.setValue('30000000')
    await wrapper.find('form').trigger('submit')
    await flushPromises()
    expect(api.savePreferences).toHaveBeenCalledWith(
      expect.objectContaining({ min_budget: 10000000, max_budget: 30000000 }),
    )
  })

  it('keeps an amount saved before the dropdowns as an option', async () => {
    const wrapper = await open({ max_budget: 7500000 })
    const high = wrapper.findAll('select').find((s) => s.text().includes('No maximum'))
    expect(high.element.value).toBe('7500000')
    expect(high.text()).toContain('75 L')
  })

  it('Clear preferences, once confirmed, saves a blank set and opens the form', async () => {
    const wrapper = await open({ preferred_city: 'Pune', max_budget: 8000000, looking_to_buy: true })
    expect(button(wrapper, 'Change preferences')).toBeTruthy()

    const ui = useUiStore()
    ui.confirm = vi.fn(() => Promise.resolve(true))
    await button(wrapper, 'Clear preferences').trigger('click')
    await flushPromises()

    expect(api.savePreferences).toHaveBeenCalledWith(
      expect.objectContaining({ preferred_city: '', max_budget: 0, looking_to_buy: false, looking_to_rent: false }),
    )
    expect(button(wrapper, 'Save preferences')).toBeTruthy()
    expect(button(wrapper, 'Clear preferences')).toBeFalsy()
  })
})
