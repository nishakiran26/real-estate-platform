<script setup>
import { onMounted, ref } from 'vue'
import { adminApi } from '@/services/api'
import { ANALYTICS_PERIODS } from '@/utils/constants'
import { formatDateTime, formatNumber, relativeTime } from '@/utils/format'
import StatTile from '@/components/common/StatTile.vue'
import { STAGE_LABELS, useCrmStore } from '@/stores/crm'
import { formatLocalDate, formatLocalDateTime } from '@/utils/crm'
import TrendChart from '@/components/common/TrendChart.vue'

const period = ref('30d')
const data = ref(null)
const loading = ref(true)
const error = ref('')

// The four things the administrator manages, each with its own count. New
// enquiries and projects are counted with a one-row page, which returns the total.
const counts = ref({ projects: 0 })

// The sales team's day: follow-ups and site visits, kept fresh by the store.
const crm = useCrmStore()
const CRM_LISTS = [
  { key: 'overdue', title: 'Pending follow-ups', due: 'overdue', empty: 'Nothing overdue.' },
  { key: 'today', title: "Today's follow-ups", due: 'today', empty: 'No follow-ups due today.' },
  { key: 'visits', title: 'Upcoming site visits', due: 'visits', empty: 'No site visits planned.' },
]

// The figures the business asked to see at launch.
const launch = ref(null)
const LAUNCH_TILES = [
  ['projects_total', 'Total projects'], ['projects_active', 'Active projects'],
  ['listings_total', 'Total listings'], ['listings_active', 'Active listings'],
  ['rent_listings', 'Rent listings'], ['sell_listings', 'Sell listings'],
  ['customer_enquiries', 'Customer enquiries'], ['broker_enquiries', 'Broker enquiries'],
  ['brochure_downloads', 'Brochure downloads'], ['customer_registrations', 'Customer registrations'],
  ['broker_registrations', 'Broker registrations'], ['owner_registrations', 'Owner registrations'],
  ['reported_listings', 'Open reports'], ['expiring_soon', 'Expiring in 7 days'],
  ['expired', 'Expired listings'], ['career_applications', 'Career applications'],
]

async function loadCounts() {
  const projects = await adminApi.properties({ project: 'true', per_page: 1 }).catch(() => null)
  counts.value = { projects: projects?.meta?.total || 0 }
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    const res = await adminApi.dashboard({ period: period.value })
    data.value = res.data
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

onMounted(() => {
  load()
  loadCounts()
  crm.refresh().catch(() => {})
  adminApi.launchStats().then((res) => { launch.value = res.data }).catch(() => {})
})
</script>

<template>
  <div class="stack">
    <div v-if="error" class="alert alert-error">{{ error }}</div>

    <div class="row-between">
      <div>
        <h2 class="mb-0">Platform overview</h2>
        <p class="muted small mb-0">Listings, people and engagement across the platform</p>
      </div>
      <select v-model="period" class="select period" @change="load">
        <option v-for="option in ANALYTICS_PERIODS" :key="option.value" :value="option.value">
          {{ option.label }}
        </option>
      </select>
    </div>

    <div class="grid grid-4 manage">
      <article class="panel manage-card">
        <span class="tiny muted">Projects</span>
        <strong>{{ formatNumber(counts.projects) }}</strong>
        <div class="row-wrap">
          <RouterLink class="btn btn-primary btn-sm" :to="{ name: 'admin-properties', query: { project: 'true' } }">
            Manage
          </RouterLink>
          <RouterLink class="btn btn-outline btn-sm" :to="{ name: 'client-property-new' }">Add</RouterLink>
        </div>
      </article>
      <article class="panel manage-card" :class="{ attention: data?.stats?.pending_properties }">
        <span class="tiny muted">Property posts waiting for approval</span>
        <strong>{{ formatNumber(data?.stats?.pending_properties || 0) }}</strong>
        <div class="row-wrap">
          <RouterLink class="btn btn-primary btn-sm" :to="{ name: 'admin-approvals' }">Review</RouterLink>
          <RouterLink class="btn btn-outline btn-sm" :to="{ name: 'admin-properties', query: { project: 'false' } }">
            All posts
          </RouterLink>
        </div>
      </article>
      <article class="panel manage-card" :class="{ attention: crm.unseenEnquiries }">
        <span class="tiny muted">New enquiries not seen yet</span>
        <strong>{{ formatNumber(crm.unseenEnquiries) }}</strong>
        <div class="row-wrap">
          <RouterLink class="btn btn-primary btn-sm" :to="{ name: 'admin-crm-enquiries' }">Open</RouterLink>
          <RouterLink class="btn btn-outline btn-sm" :to="{ name: 'admin-crm' }">Customers</RouterLink>
        </div>
      </article>
      <article class="panel manage-card">
        <span class="tiny muted">Users</span>
        <strong>{{ formatNumber(data?.stats?.total_users || 0) }}</strong>
        <div class="row-wrap">
          <RouterLink class="btn btn-primary btn-sm" :to="{ name: 'admin-users' }">Manage</RouterLink>
        </div>
      </article>
    </div>

    <!-- CRM: the sales team's day -->
    <section v-if="crm.summary" class="panel">
      <div class="panel-head">
        <h3>Leads and follow-ups</h3>
        <RouterLink class="btn btn-outline btn-sm" :to="{ name: 'admin-crm' }">Open CRM</RouterLink>
      </div>
      <div v-if="crm.summary.sheets?.failing" class="alert alert-error mb-2">
        Google Sheets sync is failing: {{ crm.summary.sheets.last_error }}
        <RouterLink :to="{ name: 'admin-crm' }">Retry</RouterLink>
      </div>
      <div class="grid grid-4 mb-2">
        <RouterLink :to="{ name: 'admin-crm', query: { due: 'new' } }" class="tile-link">
          <StatTile label="New leads" :value="crm.summary.new_leads" :tone="crm.summary.new_leads ? 'warning' : 'default'" />
        </RouterLink>
        <RouterLink :to="{ name: 'admin-crm', query: { due: 'today' } }" class="tile-link">
          <StatTile label="Today's follow-ups" :value="crm.summary.todays_follow_ups" />
        </RouterLink>
        <RouterLink :to="{ name: 'admin-crm', query: { due: 'overdue' } }" class="tile-link">
          <StatTile label="Pending follow-ups" meta="Due before today" :value="crm.summary.overdue_follow_ups" :tone="crm.summary.overdue_follow_ups ? 'danger' : 'default'" />
        </RouterLink>
        <RouterLink :to="{ name: 'admin-crm', query: { due: 'visits' } }" class="tile-link">
          <StatTile label="Site visits" :meta="`${crm.summary.todays_visits} today`" :value="crm.summary.upcoming_visits" />
        </RouterLink>
      </div>
      <div class="grid grid-3">
        <div v-for="list in CRM_LISTS" :key="list.key" class="crm-list">
          <div class="row-between mb-1">
            <strong class="small">{{ list.title }}</strong>
            <RouterLink class="tiny" :to="{ name: 'admin-crm', query: { due: list.due } }">See all</RouterLink>
          </div>
          <p v-if="!crm.summary[list.key]?.length" class="tiny muted">{{ list.empty }}</p>
          <RouterLink
            v-for="lead in crm.summary[list.key]"
            :key="lead.id"
            class="crm-row"
            :to="{ name: 'admin-crm-lead', params: { id: lead.id } }"
          >
            <span class="small"><strong>{{ lead.name }}</strong> <span class="muted">{{ lead.lead_id }}</span></span>
            <span class="tiny muted">
              {{ list.key === 'visits' ? formatLocalDate(lead.site_visit_date) : formatLocalDateTime(lead.next_follow_up_at) }}
              · {{ STAGE_LABELS[lead.stage] }}<template v-if="lead.assigned_to"> · {{ lead.assigned_to }}</template>
            </span>
          </RouterLink>
        </div>
      </div>
    </section>

    <section v-if="launch" class="panel">
      <div class="panel-head"><h3>Launch figures</h3></div>
      <div class="grid grid-4">
        <StatTile v-for="[key, label] in LAUNCH_TILES" :key="key" :label="label" :value="launch[key] || 0" />
      </div>
    </section>

    <div class="grid grid-4">
      <StatTile label="Total users" :value="data?.stats?.total_users || 0" />
      <StatTile label="Owners, brokers & builders" :value="data?.stats?.total_clients || 0" />
      <StatTile label="Buyers" :value="data?.stats?.total_customers || 0" />
      <StatTile label="Total properties" :value="data?.stats?.total_properties || 0" />
    </div>

    <div class="grid grid-4">
      <StatTile label="Published" :value="data?.stats?.active_properties || 0" tone="success" />
      <StatTile
        label="Awaiting review"
        :value="data?.stats?.pending_properties || 0"
        tone="warning"
        meta="Needs an approval decision"
      />
      <StatTile label="Rejected" :value="data?.stats?.rejected_properties || 0" tone="danger" />
      <StatTile label="Drafts" :value="data?.stats?.draft_properties || 0" />
    </div>

    <!-- The catalogue splits two ways, and the totals above hide which half is
         growing. This row only appears once there is rental stock to report. -->
    <div v-if="data?.stats?.rental_properties" class="grid grid-4">
      <StatTile label="For sale" :value="data?.stats?.sale_properties || 0" />
      <StatTile label="To rent" :value="data?.stats?.rental_properties || 0" />
      <StatTile
        label="Let"
        :value="data?.stats?.rented_properties || 0"
        meta="Live listings that are off the market"
      />
      <StatTile
        label="Expiring soon"
        :value="data?.stats?.expiring_soon || 0"
        :tone="data?.stats?.expiring_soon ? 'warning' : undefined"
        meta="Rentals lapsing within 14 days"
      />
    </div>

    <div class="grid grid-4">
      <StatTile label="Property views" :value="data?.stats?.total_views || 0" />
      <StatTile label="Unique visitors" :value="data?.stats?.unique_visitors || 0" />
      <StatTile
        label="Inquiries"
        :value="data?.stats?.total_inquiries || 0"
        :meta="
          data?.stats?.rent_leads
            ? `${data.stats.buy_leads} to buy, ${data.stats.rent_leads} to rent`
            : undefined
        "
      />
      <StatTile label="WhatsApp leads" :value="data?.stats?.whatsapp_leads || 0" />
    </div>

    <div class="charts">
      <TrendChart title="Daily visitors" :series="data?.charts?.visitors || []" />
      <TrendChart title="Property views" :series="data?.charts?.views || []" color="var(--info-600)" />
      <TrendChart title="New leads" :series="data?.charts?.inquiries || []" color="var(--accent-600)" />
      <TrendChart
        title="New registrations"
        :series="data?.charts?.registrations || []"
        color="#7c4dcf"
      />
    </div>

    <div class="two-col">
      <section class="panel">
        <div class="panel-head"><h3>Most viewed projects</h3></div>
        <div v-if="data?.most_viewed?.length" class="table-wrap">
          <table class="table">
            <thead>
              <tr>
                <th>Project</th>
                <th class="num">Views</th>
                <th class="num">Leads</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in data.most_viewed" :key="item.property_id">
                <td>
                  <RouterLink :to="{ name: 'admin-property-detail', params: { id: item.property_id } }">
                    {{ item.name }}
                  </RouterLink>
                </td>
                <td class="num">{{ formatNumber(item.views) }}</td>
                <td class="num">{{ formatNumber(item.inquiries) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="muted small mb-0">No views recorded in this period.</p>
      </section>

      <section class="panel">
        <div class="panel-head"><h3>Most contacted projects</h3></div>
        <div v-if="data?.most_contacted?.length" class="table-wrap">
          <table class="table">
            <thead>
              <tr>
                <th>Project</th>
                <th class="num">Leads</th>
                <th class="num">Conversion</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="item in data.most_contacted" :key="item.property_id">
                <td>
                  <RouterLink :to="{ name: 'admin-property-detail', params: { id: item.property_id } }">
                    {{ item.name }}
                  </RouterLink>
                </td>
                <td class="num">{{ formatNumber(item.inquiries) }}</td>
                <td class="num">{{ item.conversion_rate.toFixed(1) }}%</td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-else class="muted small mb-0">No inquiries in this period.</p>
      </section>

      <section class="panel">
        <div class="panel-head"><h3>Popular cities</h3></div>
        <ul v-if="data?.popular_cities?.length" class="rank">
          <li v-for="(item, index) in data.popular_cities" :key="item.slug">
            <span class="rank-no">{{ index + 1 }}</span>
            <span class="grow">{{ item.label }}</span>
            <strong>{{ formatNumber(item.count) }}</strong>
          </li>
        </ul>
        <p v-else class="muted small mb-0">No data yet.</p>
      </section>

      <section class="panel">
        <div class="panel-head"><h3>Most searched localities</h3></div>
        <ul v-if="data?.searched_localities?.length" class="rank">
          <li v-for="(item, index) in data.searched_localities" :key="item.slug || index">
            <span class="rank-no">{{ index + 1 }}</span>
            <span class="grow">{{ item.label }}</span>
            <strong>{{ formatNumber(item.count) }}</strong>
          </li>
        </ul>
        <p v-else class="muted small mb-0">No searches recorded yet.</p>
      </section>

      <section class="panel">
        <div class="panel-head">
          <h3>Recent registrations</h3>
          <RouterLink class="btn btn-ghost btn-sm" :to="{ name: 'admin-users' }">All users</RouterLink>
        </div>
        <ul v-if="data?.recent_registrations?.length" class="rank">
          <li v-for="user in data.recent_registrations" :key="user.id">
            <span class="grow">
              <strong>{{ user.full_name }}</strong>
              <div class="tiny muted">{{ user.email }}</div>
            </span>
            <span class="tiny muted">{{ relativeTime(user.created_at) }}</span>
          </li>
        </ul>
        <p v-else class="muted small mb-0">No new registrations.</p>
      </section>

      <section class="panel">
        <div class="panel-head">
          <h3>Recent inquiries</h3>
          <RouterLink class="btn btn-ghost btn-sm" :to="{ name: 'admin-inquiries' }">
            All leads
          </RouterLink>
        </div>
        <ul v-if="data?.recent_inquiries?.length" class="rank">
          <li v-for="lead in data.recent_inquiries" :key="lead.id">
            <span class="grow">
              <strong>{{ lead.name }}</strong>
              <div class="tiny muted">{{ lead.property?.name }}</div>
            </span>
            <span class="tiny muted">{{ formatDateTime(lead.created_at) }}</span>
          </li>
        </ul>
        <p v-else class="muted small mb-0">No inquiries yet.</p>
      </section>
    </div>
  </div>
</template>

<style scoped>
.tile-link { color: inherit; text-decoration: none; }
.crm-list { border: 1px solid var(--ink-100); border-radius: var(--radius); padding: 12px; }
.crm-row { display: flex; flex-direction: column; padding: 8px 0; border-top: 1px solid var(--ink-100); color: inherit; text-decoration: none; }
.crm-row:hover strong { color: var(--brand-700, #1f4e8c); }
.manage-card { display: flex; flex-direction: column; gap: 8px; padding: 18px; }
.manage-card strong { font-size: 1.8rem; line-height: 1.1; color: var(--brand-800); }
.manage-card.attention { border-left: 4px solid var(--accent-600); }
.period { width: auto; min-width: 160px; }
.charts { display: grid; grid-template-columns: repeat(auto-fit, minmax(280px, 1fr)); gap: 16px; }
.two-col { display: grid; grid-template-columns: repeat(auto-fit, minmax(330px, 1fr)); gap: 20px; align-items: start; }

.rank { list-style: none; margin: 0; padding: 0; display: grid; gap: 10px; }
.rank li { display: flex; align-items: center; gap: 12px; padding-bottom: 9px; border-bottom: 1px solid var(--ink-100); }
.rank li:last-child { border-bottom: 0; padding-bottom: 0; }
.rank-no {
  width: 22px; height: 22px;
  display: grid; place-items: center;
  border-radius: 50%;
  background: var(--brand-50);
  color: var(--brand-800);
  font-size: 0.72rem;
  font-weight: 800;
}
</style>
