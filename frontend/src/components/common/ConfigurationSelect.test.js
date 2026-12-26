import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import { createPinia, setActivePinia } from 'pinia'
import ConfigurationSelect from './ConfigurationSelect.vue'

export const MASTER = [
  { value: '1-rk', label: '1 RK', group: 'APARTMENTS & BHK', bedrooms: 1 },
  { value: '2-bhk', label: '2 BHK', group: 'APARTMENTS & BHK', bedrooms: 2 },
  { value: '2.5-bhk', label: '2.5 BHK', group: 'APARTMENTS & BHK', bedrooms: 2 },
  { value: 'villa', label: 'Villa', group: 'INDEPENDENT PROPERTIES', bedrooms: 0 },
  { value: 'bungalow', label: 'Bungalow', group: 'INDEPENDENT PROPERTIES', bedrooms: 0 },
  { value: 'residential-plot', label: 'Residential Plot', group: 'PLOTS & LAND', bedrooms: 0 },
]
vi.mock('@/services/http', () => ({ configureAuth: vi.fn() }))
vi.mock('@/services/api', () => ({
  authApi: {},
  customerApi: {},
  publicApi: {
    meta: () =>
      Promise.resolve({
        data: {
          configurations: MASTER,
          configuration_groups: ['APARTMENTS & BHK', 'INDEPENDENT PROPERTIES', 'PLOTS & LAND'],
        },
      }),
  },
}))

async function render(props = {}) {
  const wrapper = mount(ConfigurationSelect, { props })
  await flushPromises()
  return wrapper
}

describe('ConfigurationSelect', () => {
  beforeEach(() => setActivePinia(createPinia()))

  it('starts at Any Configuration, with the three groups as headings', async () => {
    const wrapper = await render()
    const options = wrapper.findAll('option')
    expect(options[0].text()).toBe('Any Configuration')
    expect(wrapper.element.value).toBe('')
    // Headings are optgroups: shown, never selectable.
    expect(wrapper.findAll('optgroup').map((g) => g.attributes('label'))).toEqual([
      'APARTMENTS & BHK', 'INDEPENDENT PROPERTIES', 'PLOTS & LAND',
    ])
    expect(wrapper.findAll('optgroup')[1].findAll('option').map((o) => o.text())).toEqual(['Villa', 'Bungalow'])
  })

  it('binds the code by default and the label when asked', async () => {
    const byCode = await render()
    await byCode.setValue('2.5-bhk')
    expect(byCode.emitted('update:modelValue').at(-1)).toEqual(['2.5-bhk'])

    const byLabel = await render({ valueField: 'label' })
    await byLabel.setValue('Residential Plot')
    expect(byLabel.emitted('update:modelValue').at(-1)).toEqual(['Residential Plot'])
  })

  it('keeps showing a saved value that is not on the list', async () => {
    const wrapper = await render({ modelValue: 'Type A', valueField: 'label' })
    expect(wrapper.element.value).toBe('Type A')
  })

  it('as a required choice, the blank prompt cannot be picked', async () => {
    const wrapper = await render({ required: true, anyLabel: 'Select configuration' })
    expect(wrapper.findAll('option')[0].attributes('disabled')).toBeDefined()
  })
})
