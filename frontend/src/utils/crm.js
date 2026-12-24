/**
 * The CRM sends follow-up times as "2026-12-24T10:30" in Indian time, the
 * value a date-time input takes. These format them without letting the
 * browser's own time zone shift them.
 */
const MONTHS = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']

export function formatLocalDateTime(value) {
  if (!value) return '-'
  const m = /^(\d{4})-(\d{2})-(\d{2})(?:T(\d{2}):(\d{2}))?/.exec(value)
  if (!m) return value
  const [, y, mo, d, h, mi] = m
  const date = `${Number(d)} ${MONTHS[Number(mo) - 1]} ${y}`
  if (h === undefined) return date
  const hour = Number(h)
  const suffix = hour >= 12 ? 'PM' : 'AM'
  return `${date}, ${hour % 12 || 12}:${mi} ${suffix}`
}

export function formatLocalDate(value) {
  return value ? formatLocalDateTime(String(value).slice(0, 10)) : '-'
}

/** wa.me wants the number with its country code and no "+". */
export function whatsappFor(mobile) {
  const digits = String(mobile || '').replace(/\D/g, '')
  return digits.length === 10 ? `https://wa.me/91${digits}` : `https://wa.me/${digits}`
}

export const FOLLOW_UP_VARIANT = { overdue: 'danger', today: 'warning', upcoming: 'info' }
