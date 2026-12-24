import { defineStore } from 'pinia'
import { adminApi, customerApi } from '@/services/api'

/**
 * The administrator's live CRM state: the unseen-enquiry count for the menu
 * badge, the follow-up figures, and the notification bell. It refreshes every
 * minute while the admin console is open.
 */
export const useCrmStore = defineStore('crm', {
  state: () => ({
    summary: null,
    options: null,
    notifications: [],
    unreadNotifications: 0,
    timer: null,
  }),

  getters: {
    unseenEnquiries: (state) => state.summary?.unseen_enquiries || 0,
    followUpsDue: (state) =>
      (state.summary?.todays_follow_ups || 0) + (state.summary?.overdue_follow_ups || 0),
  },

  actions: {
    async refresh() {
      const [summary, notes] = await Promise.allSettled([
        adminApi.crmSummary(),
        customerApi.notifications({ per_page: 15 }),
      ])
      if (summary.status === 'fulfilled') this.summary = summary.value.data
      if (notes.status === 'fulfilled') {
        const list = notes.value.data || []
        const fresh = list.filter((n) => !n.read_at)
        const known = new Set(this.notifications.map((n) => n.id))
        const arrived = this.notifications.length ? fresh.filter((n) => !known.has(n.id)) : []
        this.notifications = list
        this.unreadNotifications = fresh.length
        return arrived
      }
      return []
    },

    async loadOptions() {
      if (!this.options) {
        const res = await adminApi.crmOptions()
        this.options = res.data
      }
      return this.options
    },

    async markRead(notification) {
      if (notification.read_at) return
      notification.read_at = new Date().toISOString()
      this.unreadNotifications = Math.max(0, this.unreadNotifications - 1)
      await customerApi.markNotificationRead(notification.id).catch(() => {})
    },

    async markAllRead() {
      this.notifications.forEach((n) => (n.read_at = n.read_at || new Date().toISOString()))
      this.unreadNotifications = 0
      await customerApi.markAllNotificationsRead().catch(() => {})
    },

    /** Starts the minute-by-minute refresh; onArrive gets new notifications. */
    start(onArrive) {
      if (this.timer) return
      const tick = async () => {
        const arrived = await this.refresh().catch(() => [])
        if (arrived.length && onArrive) onArrive(arrived)
      }
      tick()
      this.timer = setInterval(tick, 60000)
    },

    stop() {
      clearInterval(this.timer)
      this.timer = null
    },
  },
})

/** Words for the CRM's stored values, used where the options are not loaded. */
export const STAGE_LABELS = {
  NEW_LEAD: 'New Lead',
  CONTACTED: 'Contacted',
  INTERESTED: 'Interested',
  SITE_VISIT: 'Site Visit',
  NEGOTIATION: 'Negotiation',
  BOOKING: 'Booking',
  DEAL_CLOSED: 'Deal Closed',
  LOST: 'Lost',
}

export const STAGE_VARIANT = {
  NEW_LEAD: 'warning',
  CONTACTED: 'info',
  INTERESTED: 'info',
  SITE_VISIT: 'featured',
  NEGOTIATION: 'featured',
  BOOKING: 'success',
  DEAL_CLOSED: 'success',
  LOST: 'neutral',
}

export const SOURCE_LABELS = {
  HOME_POPUP: 'Homepage pop-up',
  CONTACT: 'Contact form',
  BROKER: 'Broker form',
  PROPERTY_ENQUIRY: 'Property enquiry',
  VISIT_REQUEST: 'Site visit request',
  BROCHURE: 'Brochure download',
  WHATSAPP: 'WhatsApp button',
  CALL: 'Call button',
  EMAIL: 'Email button',
  MANUAL: 'Added by the team',
}

export const PRIORITY_VARIANT = { HOT: 'danger', WARM: 'warning', COLD: 'info' }
