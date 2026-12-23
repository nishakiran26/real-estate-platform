import { defineStore } from 'pinia'
import { publicApi } from '@/services/api'
import { AGENT_RERA_NUMBER, CONTACT_PHONE_DISPLAY } from '@/utils/site'

/**
 * The central contact details and feature switches, set by the administrator.
 * The built-in values are used until the server answers, so the header never
 * renders without a phone number.
 */
export const useSettingsStore = defineStore('settings', {
  state: () => ({
    contactPhone: CONTACT_PHONE_DISPLAY,
    whatsappNumber: CONTACT_PHONE_DISPLAY,
    businessEmail: '',
    domain: '',
    grievanceContact: '',
    serviceArea: 'Pune, Maharashtra',
    agentReraNumber: AGENT_RERA_NUMBER,
    features: { mobile_otp: false, email_otp: true },
    payments: { enabled: false },
    loaded: false,
    loading: null,
  }),

  getters: {
    /** The phone number as a dialler expects it: +919373238195. */
    phoneTel: (state) => '+' + digits(state.contactPhone),
    /** The WhatsApp number as wa.me expects it: 919373238195. */
    whatsappDigits: (state) => digits(state.whatsappNumber || state.contactPhone),
    mobileOtpEnabled: (state) => Boolean(state.features?.mobile_otp),
  },

  actions: {
    apply(data) {
      if (!data) return
      this.contactPhone = data.contact_phone || this.contactPhone
      this.whatsappNumber = data.whatsapp_number || data.contact_phone || this.whatsappNumber
      this.businessEmail = data.business_email || ''
      this.domain = data.domain || ''
      this.grievanceContact = data.grievance_contact || ''
      this.serviceArea = data.service_area || this.serviceArea
      this.agentReraNumber = data.agent_rera_number || this.agentReraNumber
      this.features = data.features || this.features
      this.payments = data.payments || this.payments
      this.loaded = true
    },

    /** Loads once per visit; callers can await it or ignore it. */
    load(force = false) {
      if (this.loaded && !force) return Promise.resolve()
      if (!this.loading) {
        this.loading = publicApi
          .settings()
          .then((res) => this.apply(res.data))
          .catch(() => {})
          .finally(() => {
            this.loading = null
          })
      }
      return this.loading
    },

    /** A wa.me link to the central number, with an optional prefilled text. */
    whatsappLink(text = '') {
      const base = `https://wa.me/${this.whatsappDigits}`
      return text ? `${base}?text=${encodeURIComponent(text)}` : base
    },
  },
})

function digits(value) {
  let d = String(value || '').replace(/\D/g, '')
  // A ten-digit Indian number is given its country code.
  if (d.length === 10) d = '91' + d
  return d
}
