import { publicApi } from '@/services/api'

/**
 * Records a press of a Call, WhatsApp or Email button, so the sales team sees
 * the contact attempt in New Enquiries. It never gets in the way: the link
 * opens whether or not the request succeeds.
 *
 * @param {'CALL'|'WHATSAPP'|'EMAIL'} channel
 * @param {number|null} propertyId the listing the button belongs to, if any
 */
export function trackContact(channel, propertyId = null) {
  const eventType = { CALL: 'PHONE_CLICK', WHATSAPP: 'WHATSAPP_CLICK', EMAIL: 'EMAIL_CLICK' }[channel]
  if (!eventType) return
  const payload = {
    event_type: eventType,
    metadata: JSON.stringify({ page: typeof window !== 'undefined' ? window.location.pathname : '' }),
  }
  if (propertyId) payload.property_id = propertyId
  publicApi.trackEvent(payload).catch(() => {})
}
