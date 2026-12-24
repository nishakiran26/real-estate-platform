import { describe, expect, it } from 'vitest'
import { mount } from '@vue/test-utils'
import ChangesTable from './ChangesTable.vue'

describe('ChangesTable', () => {
  it('shows each changed field with the live value and the new one', () => {
    const wrapper = mount(ChangesTable, {
      props: {
        changes: [
          { field: 'Unit 1', from: '2 BHK · ₹75,00,000', to: '2 BHK · ₹79,00,000' },
          { field: 'Pincode', from: '', to: '411045' },
          { field: 'Brokerage', from: '1%', to: '' },
        ],
        toLabel: 'Your change',
      },
    })
    const rows = wrapper.findAll('tbody tr').map((r) => r.text())
    expect(rows[0]).toContain('Unit 1')
    expect(rows[0]).toContain('₹75,00,000')
    expect(rows[0]).toContain('₹79,00,000')
    expect(rows[1]).toContain('(empty)')
    expect(rows[2]).toContain('(removed)')
    expect(wrapper.find('thead').text()).toContain('Your change')
  })
})
