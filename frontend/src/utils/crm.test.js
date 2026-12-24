import { describe, expect, it } from 'vitest'
import { formatLocalDate, formatLocalDateTime, whatsappFor } from './crm'

describe('CRM formatting', () => {
  it('shows a follow-up time as given, without shifting time zones', () => {
    expect(formatLocalDateTime('2026-12-24T10:30')).toBe('24 Dec 2026, 10:30 AM')
    expect(formatLocalDateTime('2026-12-24T15:05')).toBe('24 Dec 2026, 3:05 PM')
    expect(formatLocalDateTime('2026-12-24T00:15')).toBe('24 Dec 2026, 12:15 AM')
    expect(formatLocalDateTime('')).toBe('-')
  })

  it('shows a site visit date', () => {
    expect(formatLocalDate('2027-01-02')).toBe('2 Jan 2027')
  })

  it('adds the country code for WhatsApp', () => {
    expect(whatsappFor('9373238195')).toBe('https://wa.me/919373238195')
    expect(whatsappFor('+91 93732 38195')).toBe('https://wa.me/919373238195')
  })
})
