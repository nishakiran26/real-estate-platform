import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import { createMemoryHistory, createRouter } from 'vue-router'
import StatTile from './StatTile.vue'

const router = createRouter({
  history: createMemoryHistory(),
  routes: [
    { path: '/', name: 'home', component: { template: '<div />' } },
    { path: '/saved', name: 'customer-saved', component: { template: '<div />' } },
  ],
})

describe('StatTile', () => {
  it('is a link to its page when given one', () => {
    const wrapper = mount(StatTile, {
      props: { label: 'Saved properties', value: 3, to: { name: 'customer-saved' } },
      global: { plugins: [router] },
    })
    expect(wrapper.element.tagName).toBe('A')
    expect(wrapper.attributes('href')).toBe('/saved')
    expect(wrapper.text()).toContain('3')
  })

  it('stays a plain tile without one', () => {
    const wrapper = mount(StatTile, { props: { label: 'Views', value: 5 }, global: { plugins: [router] } })
    expect(wrapper.element.tagName).toBe('DIV')
  })
})
