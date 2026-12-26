<script setup>
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { clientApi } from '@/services/api'
import { useAuthStore } from '@/stores/auth'
import { usePropertyStore } from '@/stores/property'
import { useUiStore } from '@/stores/ui'
import { DOC_TYPES, MEDIA_TYPES, STATUS_VARIANT } from '@/utils/constants'
import { formatDate, formatPrice, humanise } from '@/utils/format'
import { MIN_WORDS, wordCount } from '@/utils/words'
import WordCounter from '@/components/common/WordCounter.vue'
import ChangesTable from '@/components/property/ChangesTable.vue'
import ConfigurationSelect from '@/components/common/ConfigurationSelect.vue'

const route = useRoute()
const router = useRouter()
const store = usePropertyStore()
const ui = useUiStore()
const auth = useAuthStore()

const propertyId = computed(() => (route.params.id ? Number(route.params.id) : null))
const isEdit = computed(() => Boolean(propertyId.value))

// Sale (BUY) or rent. Chosen on a new listing, from ?purpose= when the person
// came from the Sell page, and fixed once the listing exists.
const purpose = ref(String(route.query.purpose || '').toUpperCase() === 'RENT' ? 'RENT' : 'BUY')
const isRent = computed(() => purpose.value === 'RENT')

// Only the administrator adds builder projects. A project needs its RERA
// registration; a single flat from an owner or broker does not.
const isProject = ref(auth.isAdmin && route.query.project !== '0' && !route.query.purpose)
const showRera = computed(() => auth.isAdmin && isProject.value && !isRent.value)

const rental = reactive({
  monthly_rent: '',
  security_deposit: '',
  // The deposit is asked as months of rent; the total is worked out.
  deposit_months: 3,
  maintenance_amount: '',
  maintenance_included: false,
  available_from: '',
  furnishing_type: 'UNFURNISHED',
  tenant_preference: 'ANYONE',
  pet_allowed: false,
  min_lease_months: 11,
  max_lease_months: 0,
  notice_period_days: 30,
})

// basics | configurations | rera | media | review. The first save moves to the
// edit page, which starts again on the step it is given here.
const step = ref(String(route.query.step || 'basics'))
const steps = computed(() =>
  [
    { key: 'basics', label: 'Basics' },
    { key: 'configurations', label: isRent.value ? 'Unit & rent' : 'Units & price' },
    showRera.value ? { key: 'rera', label: 'RERA' } : null,
    { key: 'media', label: 'Photos & documents' },
    { key: 'review', label: 'Review' },
  ].filter(Boolean),
)

// Where this person's listings are managed.
const listRoute = computed(() =>
  auth.isAdmin ? { name: 'admin-properties' } : { name: 'client-properties' },
)

// Who is posting: a broker must state the brokerage; an owner need not.
const posterType = ref('')
const isBroker = computed(() => posterType.value === 'AGENT')

// Project status tags (admin only). Contradictory pairs need the override.
const constructionTags = ref([])
const tagsOverride = ref(false)
const TAG_CONFLICTS = [
  ['UPCOMING', 'UNDER_CONSTRUCTION'], ['UPCOMING', 'READY_TO_MOVE'], ['UPCOMING', 'SOLD_OUT'],
  ['UNDER_CONSTRUCTION', 'READY_TO_MOVE'],
]
const tagConflict = computed(() => {
  const all = new Set([form.construction_status, ...constructionTags.value])
  const pair = TAG_CONFLICTS.find(([a, b]) => all.has(a) && all.has(b))
  return pair ? `${humanise(pair[0])} and ${humanise(pair[1])} contradict each other.` : ''
})
function toggleTag(value) {
  constructionTags.value = constructionTags.value.includes(value)
    ? constructionTags.value.filter((t) => t !== value)
    : [...constructionTags.value, value]
}

// "₹25,000 × 3 months = ₹75,000"
const depositTotal = computed(() => (Number(rental.monthly_rent) || 0) * (Number(rental.deposit_months) || 0))

const form = reactive({
  name: '',
  brokerage_details: '',
  project_name: '',
  builder_name: '',
  property_type: 'APARTMENT',
  construction_status: 'UNDER_CONSTRUCTION',
  city_id: '',
  locality_id: '',
  address: '',
  pincode: '',
  latitude: '',
  longitude: '',
  description: '',
  possession_date: '',
  meta_title: '',
  meta_description: '',
})

const configurations = ref([])
const amenityIds = ref([])
const rera = reactive({
  registration_number: '',
  authority: 'MahaRERA',
  registration_date: '',
  completion_date: '',
})

const property = ref(null)
const media = ref([])
const documents = ref([])
const statusHistory = ref([])

const loading = ref(false)
const saving = ref(false)
const uploading = ref(false)
const error = ref('')
const fieldErrors = ref({})

// ---- Step by step -------------------------------------------------------
// Each step is saved with its own "Save & continue" button. Before saving,
// the step's own fields are checked here, so the person is told exactly what
// is missing and where, instead of a general "validation failed".
const problems = ref([])
const problemsBox = ref(null)
const stepIndex = computed(() => steps.value.findIndex((s) => s.key === step.value))
const isLastStep = computed(() => stepIndex.value === steps.value.length - 1)
function stepLabel(key) {
  return steps.value.find((s) => s.key === key)?.label || 'Basics'
}
function goTo(key) {
  step.value = steps.value.some((s) => s.key === key) ? key : 'basics'
  window.scrollTo({ top: 0, behavior: 'smooth' })
}
function goPrev() {
  if (stepIndex.value > 0) goTo(steps.value[stepIndex.value - 1].key)
}
function goNext() {
  if (!isLastStep.value) goTo(steps.value[stepIndex.value + 1].key)
}

/** Which step a field is entered on, for errors the server reports. */
function stepForField(field = '') {
  if (field.startsWith('configurations') || field.startsWith('rental')) return 'configurations'
  if (field.startsWith('rera')) return showRera.value ? 'rera' : 'basics'
  if (field === 'media') return 'media'
  return 'basics'
}

function showProblems(list) {
  problems.value = list
  fieldErrors.value = Object.fromEntries(list.map((p) => [p.field, p.message]))
  if (list.length) {
    window.scrollTo({ top: 0, behavior: 'smooth' })
  }
}

// A property, society or room photo; a floor plan or map alone does not show
// the home.
const LISTING_PHOTOS = ['PROPERTY_IMAGE', 'SOCIETY_IMAGE', 'COVER_IMAGE', 'LIVING_ROOM', 'BEDROOM', 'KITCHEN', 'BATHROOM', 'BALCONY', 'BUILDING_EXTERIOR']

function checkStep(key) {
  const out = []
  const add = (field, message) => out.push({ step: key, field, message })
  if (key === 'basics') {
    if (String(form.name || '').trim().length < 3) {
      add('name', showRera.value ? 'Enter the project name (at least 3 letters)' : 'Enter a listing title (at least 3 letters), e.g. 2 BHK FLAT FOR SALE IN WAKAD')
    }
    if (!form.city_id) add('city_id', 'Choose the city')
    if (!form.locality_id) add('locality_id', 'Choose the locality')
    if (form.pincode && !/^\d{6}$/.test(String(form.pincode).trim())) add('pincode', 'Pincode must be exactly 6 digits')
    if (isBroker.value && !String(form.brokerage_details || '').trim()) {
      add('brokerage_details', 'State your brokerage, e.g. "1 month\'s rent" or "1% of the sale price". Brokers must disclose it.')
    }
    if (!String(form.address || '').trim()) add('address', 'Enter the address (street, landmark, area)')
    const words = wordCount(form.description)
    if (!words) add('description', `Write a description of at least ${MIN_WORDS.property} words`)
    else if (words < MIN_WORDS.property) add('description', `Description: at least ${MIN_WORDS.property} words are needed (${words} written, ${MIN_WORDS.property - words} more)`)
  }
  if (key === 'configurations') {
    if (isRent.value && !(Number(rental.monthly_rent) > 0)) add('rental.monthly_rent', 'Enter the monthly rent')
    const many = configurations.value.length > 1
    configurations.value.forEach((c, i) => {
      const unit = many ? `Unit ${i + 1}: ` : ''
      if (!hasConfiguration(c)) add(`configurations[${i}].configuration_type`, `${unit}choose the configuration (1 BHK, Villa, Residential Plot …)`)
      if (showRera.value && !(Number(c.carpet_area) > 0)) add(`configurations[${i}].carpet_area`, `${unit}enter the carpet area`)
      if (!isRent.value && !(Number(c.price) > 0)) add(`configurations[${i}].price`, `${unit}enter the price`)
    })
  }
  if (key === 'rera' && showRera.value && !String(rera.registration_number || '').trim()) {
    add('rera.registration_number', 'Enter the RERA registration number')
  }
  if (key === 'media') {
    const hasPhoto =
      media.value.some((m) => LISTING_PHOTOS.includes(m.media_type)) ||
      pendingFiles.value.some((f) => f.kind === 'media' && LISTING_PHOTOS.includes(f.type))
    if (!hasPhoto) add('media', 'Add at least one property or society photo (a floor plan or map alone is not enough)')
  }
  return out
}

/** Saves this step and moves on to the next one. */
async function saveStep() {
  const found = checkStep(step.value)
  showProblems(found)
  if (found.length) return
  const next = steps.value[stepIndex.value + 1]?.key || ''
  const saved = await save({ silent: true, nextStep: next })
  if (!saved) return
  ui.success(`${stepLabel(step.value)} saved`)
  goNext()
}

/** "configurations[0].price" -> "Unit 1 price", "possession_date" -> "Possession date". */
function fieldLabel(field = '') {
  const unit = field.match(/^configurations\[(\d+)\]\.(.+)$/)
  const words = (s) => s.replace(/_/g, ' ')
  if (unit) return `Unit ${Number(unit[1]) + 1} ${words(unit[2])}`
  const name = words(field.split('.').pop() || field)
  return name.charAt(0).toUpperCase() + name.slice(1)
}

/** Turns a failed request into the problems list, with the step to fix. */
function reportFailure(err) {
  const missing = err.payload?.data?.missing
  if (Array.isArray(missing) && missing.length) {
    showProblems(missing.map((m) => ({ ...m, step: m.step === 'rera' && !showRera.value ? 'basics' : m.step })))
    error.value = ''
    return
  }
  const fields = Object.entries(err.fields || {})
  if (fields.length) {
    showProblems(fields.map(([field, message]) => ({ step: stepForField(field), field, message: `${fieldLabel(field)}: ${message}` })))
    error.value = err.message
    return
  }
  if (err.status === 401) {
    error.value = 'Your session has expired. Please log in again, then save this step.'
  } else {
    error.value = err.message
  }
  ui.error(error.value)
}

const localities = computed(() =>
  store.localities.filter((locality) => String(locality.city_id) === String(form.city_id)),
)

// Owners and brokers can post only where the site is live. The administrator
// can prepare listings for an upcoming city before it opens.
function cityDisabled(city) {
  return !auth.isAdmin && !city.is_live && String(city.id) !== String(form.city_id)
}

const canEdit = computed(
  () => !property.value || ['DRAFT', 'REJECTED', 'APPROVED', 'PUBLISHED'].includes(property.value.property_status),
)

function blankConfiguration() {
  return {
    configuration_type: '',
    name: '',
    carpet_area: 0,
    built_up_area: 0,
    super_built_up_area: 0,
    bedrooms: 0,
    bathrooms: 1,
    balconies: 1,
    price: 0,
    min_price: 0,
    max_price: 0,
    availability: 'AVAILABLE',
    number_of_units: 0,
  }
}

function addConfiguration() {
  configurations.value.push(blankConfiguration())
}

// "2 BHK – 600, 700 and 800 sq.ft.": another size of the same configuration
// is one click, with the name already filled in.
function duplicateConfiguration(index) {
  const base = configurations.value[index]
  configurations.value.splice(index + 1, 0, {
    ...blankConfiguration(),
    configuration_type: base.configuration_type,
    name: base.name,
    bedrooms: base.bedrooms,
    availability: base.availability,
    bathrooms: base.bathrooms,
    balconies: base.balconies,
  })
}

function removeConfiguration(index) {
  configurations.value.splice(index, 1)
}

/** A unit has a configuration once one is chosen (or it kept an older name). */
function hasConfiguration(c) {
  return Boolean(c.configuration_type || String(c.name || '').trim())
}

/** BHK, INDEPENDENT or PLOT: which details the unit's configuration asks for. */
function configurationKind(config) {
  const option = store.configurationFor(config.configuration_type)
  if (!option) return ''
  if (option.group === 'APARTMENTS & BHK') return 'BHK'
  if (option.group === 'PLOTS & LAND') return 'PLOT'
  return 'INDEPENDENT'
}

/**
 * Choosing a configuration names the unit after it; a BHK sets the bedrooms,
 * and a plot has no rooms. For a villa or other independent home the bedroom
 * count is optional and kept as entered.
 */
function chooseConfiguration(config, code) {
  config.configuration_type = code
  const option = store.configurationFor(code)
  if (!option) return
  config.name = option.label
  if (option.group === 'APARTMENTS & BHK') config.bedrooms = option.bedrooms
  if (option.group === 'PLOTS & LAND') {
    config.bedrooms = 0
    config.bathrooms = 0
    config.balconies = 0
  }
}

function configurationSummary() {
  if (isRent.value) return ''
  return configurations.value
    .map((c) => [c.name, Number(c.carpet_area) > 0 ? `${c.carpet_area} sq.ft.` : '', formatPrice(Number(c.price) || 0)]
      .filter(Boolean).join(' – '))
    .join('\n')
}

// Photos and documents picked before the listing's first save wait here and
// are uploaded straight after it, so a new listing goes in one submission.
const pendingFiles = ref([])
function queueFile(event, kind, type) {
  const file = event.target.files?.[0]
  event.target.value = ''
  if (!file) return
  const label = (kind === 'media' ? MEDIA_TYPES : DOC_TYPES).find((t) => t.value === type)?.label || type
  pendingFiles.value.push({
    id: `${Date.now()}-${Math.random()}`, file, kind, type, label,
    preview: kind === 'media' ? URL.createObjectURL(file) : '',
  })
}
function unqueueFile(item) {
  if (item.preview) URL.revokeObjectURL(item.preview)
  pendingFiles.value = pendingFiles.value.filter((p) => p.id !== item.id)
}
async function uploadPending(id) {
  if (!pendingFiles.value.length) return true
  uploading.value = true
  let allDone = true
  for (const item of [...pendingFiles.value]) {
    try {
      if (item.kind === 'media') await clientApi.uploadMedia(id, item.file, item.type)
      else await clientApi.uploadDocument(id, item.file, item.type, item.file.name)
      unqueueFile(item)
    } catch (err) {
      allDone = false
      ui.error(`${item.file.name}: ${err.message}`)
    }
  }
  uploading.value = false
  await loadMedia(id)
  return allDone
}

function toggleAmenity(id) {
  amenityIds.value = amenityIds.value.includes(id)
    ? amenityIds.value.filter((item) => item !== id)
    : [...amenityIds.value, id]
}

function namedConfigurations() {
  return configurations.value.filter((c) => hasConfiguration(c))
}

function buildPayload() {
  // The map pin comes from the locality; nobody types coordinates.
  const { latitude, longitude, ...fields } = form // eslint-disable-line no-unused-vars
  return {
    ...fields,
    // Owner and broker listing titles are always in capitals.
    name: showRera.value ? form.name.trim() : form.name.trim().toUpperCase(),
    construction_tags: showRera.value ? constructionTags.value : [],
    construction_tags_override: showRera.value && tagsOverride.value,
    brokerage_details: isBroker.value ? form.brokerage_details.trim() : form.brokerage_details,
    city_id: Number(form.city_id) || 0,
    locality_id: Number(form.locality_id) || 0,
    configurations: namedConfigurations().length ? namedConfigurations().map((config) => ({
      ...config,
      carpet_area: Number(config.carpet_area) || 0,
      built_up_area: Number(config.built_up_area) || 0,
      super_built_up_area: Number(config.super_built_up_area) || 0,
      bedrooms: Number(config.bedrooms) || 0,
      bathrooms: Number(config.bathrooms) || 0,
      balconies: Number(config.balconies) || 0,
      price: Number(config.price) || 0,
      min_price: Number(config.min_price) || 0,
      max_price: Number(config.max_price) || 0,
      number_of_units: Number(config.number_of_units) || 0,
    })) : isEdit.value ? undefined : [],
    amenity_ids: amenityIds.value,
    rera: showRera.value && rera.registration_number ? { ...rera } : null,
    purpose: purpose.value,
    is_project: showRera.value,
    rental: isRent.value
      ? {
          ...rental,
          monthly_rent: Number(rental.monthly_rent) || 0,
          deposit_months: Number(rental.deposit_months) || 0,
          security_deposit: Number(rental.deposit_months) > 0 ? depositTotal.value : Number(rental.security_deposit) || 0,
          maintenance_amount: Number(rental.maintenance_amount) || 0,
          min_lease_months: Number(rental.min_lease_months) || 0,
          max_lease_months: Number(rental.max_lease_months) || 0,
          notice_period_days: Number(rental.notice_period_days) || 0,
          available_from: rental.available_from || '',
        }
      : null,
  }
}

async function save({ silent = false, nextStep = '', redirect = true } = {}) {
  if (isEdit.value && !(await confirmLiveEdit())) return null
  saving.value = true
  error.value = ''
  const creating = !isEdit.value
  try {
    const payload = buildPayload()
    if (!creating) delete payload.purpose
    const res = creating
      ? await clientApi.createProperty(payload)
      : await clientApi.updateProperty(propertyId.value, payload)

    property.value = res.data
    // Photos chosen before the first save are attached now.
    const uploaded = await uploadPending(res.data.id)
    if (!silent) {
      ui.success(creating ? 'Draft saved' : res.data?.pending_revision ? 'Changes saved and sent for approval' : 'Changes saved')
    }

    if (creating && redirect) {
      router.replace({ name: 'client-property-edit', params: { id: res.data.id }, query: nextStep ? { step: nextStep } : {} })
    }
    if (!uploaded) return null
    return res.data
  } catch (err) {
    reportFailure(err)
    return null
  } finally {
    saving.value = false
  }
}

// Waiting for review (or already live): the submit button shows that, disabled.
const AWAITING = ['SUBMITTED', 'UNDER_REVIEW']
const isSubmitted = computed(() => AWAITING.includes(property.value?.property_status))
const isPublished = computed(() => property.value?.property_status === 'PUBLISHED')
const submitting = ref(false)

// A live listing's changes wait for approval; the website keeps the approved
// version meanwhile. The owner is told once, before their first change.
const pendingRevision = computed(() => property.value?.pending_revision || null)
const editsNeedApproval = computed(() => ['PUBLISHED', 'APPROVED'].includes(property.value?.property_status) && !auth.isAdmin)
const liveEditAcknowledged = ref(false)
async function confirmLiveEdit() {
  if (!editsNeedApproval.value || pendingRevision.value || liveEditAcknowledged.value) return true
  const ok = await ui.confirm({
    title: 'This listing is live on the website',
    message:
      'Your changes will be checked by our team before they appear on the website. Until they are approved, buyers keep seeing the current version.\n\nYou can keep editing: everything you save is reviewed together.',
    confirmLabel: 'Save for review',
  })
  if (ok) liveEditAcknowledged.value = true
  return ok
}

async function refreshListing() {
  if (!propertyId.value) return
  try {
    property.value = (await clientApi.property(propertyId.value)).data
  } catch {
    // The banner catches up on the next save.
  }
}

async function withdrawChanges() {
  const ok = await ui.confirm({
    title: 'Discard your pending changes?',
    message: 'The listing goes back to what the website shows now, and photos you added since are removed.',
    confirmLabel: 'Discard changes',
    danger: true,
  })
  if (!ok) return
  try {
    await clientApi.withdrawRevision(propertyId.value)
    showProblems([])
    await loadListing()
    ui.success('Your pending changes were discarded')
  } catch (err) {
    ui.error(err.message)
  }
}

async function submitForReview() {
  if (submitting.value || isSubmitted.value || isPublished.value) return
  // Every step is checked before anything is sent, and everything missing is
  // listed at once with a link to its step.
  const found = steps.value.flatMap((s) => checkStep(s.key))
  showProblems(found)
  if (found.length) {
    ui.error(found.length === 1 ? found[0].message : `${found.length} things need attention before submitting`)
    return
  }

  // One confirmation, covering every configuration, then one submission:
  // the listing, its configurations and any photos picked are saved together.
  const summary = configurationSummary()
  const confirmed = await ui.confirm(
    auth.isAdmin
      ? {
          title: 'Publish this listing?',
          message: `It will be visible to everyone straight away.${summary ? `\n\n${summary}` : ''}`,
          confirmLabel: 'Publish',
        }
      : {
          title: 'Submit for review?',
          message: `Our team checks every listing before it is published. You will be notified when it is approved, or told what to fix.${summary ? `\n\n${summary}` : ''}`,
          confirmLabel: 'Submit for review',
        },
  )
  if (!confirmed) return

  // Whatever is on the form is saved first, so pressing Submit without
  // "Save as draft" loses nothing. A new listing stays on this page until the
  // submission has gone through too.
  submitting.value = true
  const creating = !isEdit.value
  try {
    const saved = await save({ silent: true, redirect: false })
    if (!saved) {
      if (creating && property.value?.id) {
        router.replace({ name: 'client-property-edit', params: { id: property.value.id }, query: { step: 'review' } })
      }
      return
    }
    try {
      const res = await clientApi.submitProperty(saved.id)
      property.value = res.data || { ...saved, property_status: auth.isAdmin ? 'PUBLISHED' : 'SUBMITTED' }
      showProblems([])
      ui.success(auth.isAdmin ? 'Published' : 'Saved and submitted for review')
    } catch (err) {
      reportFailure(err)
    }
    if (creating) {
      router.replace({ name: 'client-property-edit', params: { id: saved.id }, query: { step: 'review' } })
    }
  } finally {
    submitting.value = false
  }
}

async function uploadMedia(event, mediaType) {
  const file = event.target.files?.[0]
  if (!file || !propertyId.value) return
  if (!(await confirmLiveEdit())) {
    event.target.value = ''
    return
  }
  uploading.value = true
  try {
    await clientApi.uploadMedia(propertyId.value, file, mediaType)
    await loadMedia()
    if (editsNeedApproval.value) {
      await refreshListing()
      ui.success('Photo added. It appears on the website once our team approves your changes.')
    } else {
      ui.success('Image uploaded')
    }
  } catch (err) {
    ui.error(err.message)
  } finally {
    uploading.value = false
    event.target.value = ''
  }
}

async function uploadDocument(event, docType) {
  const file = event.target.files?.[0]
  if (!file || !propertyId.value) return
  uploading.value = true
  try {
    await clientApi.uploadDocument(propertyId.value, file, docType, file.name)
    await loadMedia()
    ui.success('Document uploaded')
  } catch (err) {
    ui.error(err.message)
  } finally {
    uploading.value = false
    event.target.value = ''
  }
}

async function setCover(item) {
  await clientApi.setCover(propertyId.value, item.id)
  await loadMedia()
  ui.success('Cover image updated')
}

async function deleteMedia(item) {
  const confirmed = await ui.confirm({ title: 'Delete this image?', danger: true, confirmLabel: 'Delete' })
  if (!confirmed) return
  await clientApi.deleteMedia(propertyId.value, item.id)
  await loadMedia()
}

async function deleteDocument(item) {
  const confirmed = await ui.confirm({ title: `Delete ${item.name}?`, danger: true, confirmLabel: 'Delete' })
  if (!confirmed) return
  await clientApi.deleteDocument(propertyId.value, item.id)
  await loadMedia()
}

async function loadMedia(id = propertyId.value) {
  if (!id) return
  const [m, d] = await Promise.all([
    clientApi.media(id).catch(() => ({ data: [] })),
    clientApi.documents(id).catch(() => ({ data: [] })),
  ])
  media.value = m.data || []
  documents.value = d.data || []
}

onMounted(async () => {
  await store.loadReference()
  if (!auth.isAdmin) {
    clientApi.profile().then((res) => { posterType.value = res.data?.profile_type || '' }).catch(() => {})
  }
  if (!isEdit.value) {
    addConfiguration()
    // Start owners and brokers in the live city.
    if (!form.city_id && store.liveCities.length === 1) form.city_id = store.liveCities[0].id
    return
  }

  await loadListing()
})

/** Loads the listing into the form (again after pending changes are discarded). */
async function loadListing() {
  loading.value = true
  try {
    const res = await clientApi.property(propertyId.value)
    const item = res.data
    property.value = item
    if (auth.isAdmin && item.builder?.profile_type) posterType.value = item.builder.profile_type
    constructionTags.value = (item.construction_tags || []).filter((t) => t !== item.construction_status)
    tagsOverride.value = Boolean(item.construction_tags_override)
    purpose.value = item.purpose === 'RENT' ? 'RENT' : 'BUY'
    isProject.value = Boolean(item.is_project)
    if (item.rental_details) {
      Object.assign(rental, {
        ...item.rental_details,
        available_from: item.rental_details.available_from || '',
      })
    }

    Object.assign(form, {
      name: item.name,
      project_name: item.project_name,
      builder_name: item.builder_name,
      property_type: item.property_type,
      construction_status: item.construction_status,
      city_id: item.city?.id || '',
      locality_id: item.locality?.id || '',
      address: item.address,
      pincode: item.pincode,
      latitude: item.latitude || '',
      longitude: item.longitude || '',
      description: item.description,
      brokerage_details: item.brokerage_details || '',
      possession_date: item.possession_date || '',
      meta_title: item.meta_title,
      meta_description: item.meta_description,
    })

    configurations.value = (item.configurations || []).map((config) => ({ ...config }))
    if (!configurations.value.length) addConfiguration()
    amenityIds.value = (item.amenities || []).map((amenity) => amenity.id)

    if (item.rera_details) {
      Object.assign(rera, {
        registration_number: item.rera_details.registration_number || '',
        authority: item.rera_details.authority || 'MahaRERA',
        registration_date: item.rera_details.registration_date || '',
        completion_date: item.rera_details.completion_date || '',
      })
    }

    await loadMedia()
    const history = await clientApi.statusHistory(propertyId.value).catch(() => ({ data: [] }))
    statusHistory.value = history.data || []
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="form-view">
    <div class="section-head">
      <div>
        <h2>
          {{ isEdit ? 'Edit listing' : auth.isAdmin && isProject ? 'Add a project' : isRent ? 'Post a property for rent' : 'Post a property for sale' }}
        </h2>
        <p>
          <template v-if="property">
            <span class="badge" :class="`badge-${STATUS_VARIANT[property.property_status] || 'neutral'}`">
              {{ humanise(property.property_status) }}
            </span>
          </template>
          <template v-else-if="auth.isAdmin">Saved as a draft until you publish it</template>
          <template v-else>Free to post. Saved as a draft until you submit it for review.</template>
        </p>
      </div>
      <div class="row">
        <RouterLink class="btn btn-ghost" :to="listRoute">{{ isEdit ? 'Back to listings' : 'Cancel' }}</RouterLink>
      </div>
    </div>

    <div v-if="property?.rejection_reason" class="alert alert-error mb-2">
      <strong>Rejected:</strong> {{ property.rejection_reason }}
      <div class="tiny mt-1">Correct the details above and submit again.</div>
    </div>

    <div v-if="pendingRevision" class="alert alert-warning mb-2 pending-box" role="status">
      <div class="pending-head">
        <div>
          <strong>Your changes are waiting for approval.</strong>
          The website keeps showing the approved version until our team approves them.
          You can keep editing: everything you save is reviewed together.
        </div>
        <button type="button" class="btn btn-ghost btn-sm" @click="withdrawChanges">Discard my changes</button>
      </div>
      <details class="mt-1">
        <summary>See what you changed ({{ pendingRevision.changes.length }})</summary>
        <ChangesTable class="mt-1" :changes="pendingRevision.changes" to-label="Your change" />
      </details>
    </div>
    <div v-else-if="editsNeedApproval" class="alert alert-info mb-2" role="status">
      This listing is live. Changes you save are checked by our team before they appear on the website;
      buyers keep seeing the current version until then.
    </div>

    <div v-if="error && !problems.length" class="alert alert-error mb-2" role="alert">
      <strong>Could not save.</strong> {{ error }}
    </div>

    <div v-if="problems.length" ref="problemsBox" class="alert alert-error mb-2 problems" role="alert">
      <strong>
        {{ problems.length === 1 ? 'Please fix this:' : `Please fix these ${problems.length} things:` }}
      </strong>
      <ul>
        <li v-for="p in problems" :key="p.field + p.message">
          <button type="button" class="link" @click="goTo(p.step)">{{ stepLabel(p.step) }}</button>
          — {{ p.message }}
        </li>
      </ul>
    </div>

    <nav class="steps">
      <button
        v-for="(item, i) in steps"
        :key="item.key"
        type="button"
        class="step"
        :class="{ active: step === item.key, problem: problems.some((p) => p.step === item.key) }"
        @click="goTo(item.key)"
      >
        {{ i + 1 }}. {{ item.label }}
      </button>
    </nav>
    <p v-if="editsNeedApproval" class="tiny muted step-hint">
      Change any step and press <strong>Save &amp; continue</strong>. Your changes are kept for review; the website
      is not changed until they are approved.
    </p>
    <p v-else class="tiny muted step-hint">
      Fill in each step and press <strong>Save &amp; continue</strong>. Your work is saved as a draft at every step;
      nothing is visible to others until you submit it on the last step.
    </p>

    <!-- Basics ------------------------------------------------------------ -->
    <section v-show="step === 'basics'" class="panel">
      <div class="field">
        <span class="label">I want to <span class="req">*</span></span>
        <div class="purpose-toggle" role="radiogroup">
          <button
            type="button"
            class="purpose"
            :class="{ active: !isRent }"
            :disabled="isEdit"
            role="radio"
            :aria-checked="!isRent"
            @click="purpose = 'BUY'"
          >
            Sell
          </button>
          <button
            type="button"
            class="purpose"
            :class="{ active: isRent }"
            :disabled="isEdit"
            role="radio"
            :aria-checked="isRent"
            @click="purpose = 'RENT'; isProject = false"
          >
            Rent out
          </button>
        </div>
        <span v-if="isEdit" class="field-hint">
          Sale or rent cannot be changed after posting. Post a new listing instead.
        </span>
      </div>

      <label v-if="auth.isAdmin && !isRent" class="check mb-2">
        <input v-model="isProject" type="checkbox" />
        <span>This is a builder project (needs a RERA registration number)</span>
      </label>

      <div class="form-grid">
        <label class="field">
          <span class="label">
            {{ showRera ? 'Project name' : 'Listing title' }} <span class="req">*</span>
          </span>
          <input
            v-model="form.name"
            class="input"
            :class="{ 'input-error': fieldErrors.name, uppercase: !showRera }"
            :placeholder="showRera ? 'Green Valley Phase 2' : isRent ? '2 BHK FLAT FOR RENT IN BANER' : '3 BHK FLAT FOR SALE IN WAKAD'"
            required
          />
          <span v-if="!showRera" class="field-hint">Shown in capital letters.</span>
          <span v-if="fieldErrors.name" class="field-error">{{ fieldErrors.name }}</span>
        </label>

        <label class="field">
          <span class="label">{{ showRera ? 'Builder name shown on the listing' : 'Society or building name' }}</span>
          <input v-if="showRera" v-model="form.builder_name" class="input" />
          <input v-else v-model="form.project_name" class="input" placeholder="Optional" />
        </label>

        <label class="field">
          <span class="label">Property type <span class="req">*</span></span>
          <select v-model="form.property_type" class="select">
            <option v-for="type in store.propertyTypes" :key="type.value" :value="type.value">
              {{ type.label }}
            </option>
          </select>
        </label>

        <label class="field">
          <span class="label">{{ showRera ? 'Main construction status' : 'Construction status' }} <span class="req">*</span></span>
          <select v-model="form.construction_status" class="select">
            <option
              v-for="status in store.constructionStatuses"
              :key="status.value"
              :value="status.value"
            >
              {{ status.label }}
            </option>
          </select>
        </label>

        <label class="field">
          <span class="label">City <span class="req">*</span></span>
          <select v-model="form.city_id" class="select" required @change="form.locality_id = ''">
            <option value="">Select a city</option>
            <option
              v-for="city in store.cities"
              :key="city.id"
              :value="city.id"
              :disabled="cityDisabled(city)"
            >
              {{ city.name }}{{ city.is_live ? '' : ' (Upcoming soon)' }}
            </option>
          </select>
          <span v-if="fieldErrors.city_id" class="field-error">{{ fieldErrors.city_id }}</span>
        </label>

        <label class="field">
          <span class="label">Locality <span class="req">*</span></span>
          <select v-model="form.locality_id" class="select" required :disabled="!form.city_id">
            <option value="">Select a locality</option>
            <option v-for="locality in localities" :key="locality.id" :value="locality.id">
              {{ locality.name }}
            </option>
          </select>
          <span v-if="fieldErrors.locality_id" class="field-error">
            {{ fieldErrors.locality_id }}
          </span>
        </label>

        <label class="field">
          <span class="label">Pincode</span>
          <input v-model="form.pincode" class="input" :class="{ 'input-error': fieldErrors.pincode }" maxlength="6" inputmode="numeric" />
          <span v-if="fieldErrors.pincode" class="field-error">{{ fieldErrors.pincode }}</span>
        </label>

        <label v-if="!isRent" class="field">
          <span class="label">Possession date</span>
          <input v-model="form.possession_date" class="input" type="date" />
        </label>

      </div>

      <!-- Projects can carry more than one status (towers at different stages). -->
      <div v-if="showRera" class="field">
        <span class="label">Also show as</span>
        <div class="row-wrap">
          <label v-for="status in store.constructionStatuses.filter((s) => s.value !== form.construction_status)" :key="status.value" class="check">
            <input type="checkbox" :checked="constructionTags.includes(status.value)" @change="toggleTag(status.value)" />
            <span>{{ status.label }}</span>
          </label>
        </div>
        <div v-if="tagConflict" class="alert alert-warning tiny mt-1">
          {{ tagConflict }}
          <label class="check mt-1 mb-0">
            <input v-model="tagsOverride" type="checkbox" />
            <span>I have checked this and want to show both (admin override)</span>
          </label>
        </div>
      </div>

      <!-- A broker must disclose the brokerage; it is shown exactly as written. -->
      <label v-if="isBroker" class="field">
        <span class="label">Brokerage <span class="req">*</span></span>
        <input
          v-model="form.brokerage_details"
          class="input"
          :class="{ 'input-error': fieldErrors.brokerage_details }"
          maxlength="300"
          placeholder="For example: one month's rent, or 1% of the sale price"
        />
        <span class="field-hint">
          Shown on the listing as you write it, with "Broker listing – Brokerage applicable".
        </span>
        <span v-if="fieldErrors.brokerage_details" class="field-error">{{ fieldErrors.brokerage_details }}</span>
      </label>

      <label class="field">
        <span class="label">Address <span class="req">*</span></span>
        <input v-model="form.address" class="input" :class="{ 'input-error': fieldErrors.address }" placeholder="Street, landmark, area" />
        <span v-if="fieldErrors.address" class="field-error">{{ fieldErrors.address }}</span>
      </label>

      <label class="field">
        <span class="label">Description <span class="req">*</span> <span class="tiny muted">(minimum {{ MIN_WORDS.property }} words)</span></span>
        <textarea
          v-model="form.description"
          class="textarea"
          :class="{ 'input-error': fieldErrors.description }"
          rows="6"
          :placeholder="
            showRera
              ? 'Describe the project, its location advantages and what makes it distinctive.'
              : 'Describe the home: floor, facing, parking, nearby schools, offices and transport.'
          "
        ></textarea>
        <WordCounter :text="form.description" :min="MIN_WORDS.property" />
        <span v-if="fieldErrors.description" class="field-error">{{ fieldErrors.description }}</span>
      </label>

      <div class="panel-head mt-2"><h4>Amenities</h4></div>
      <div class="amenity-grid">
        <label v-for="amenity in store.amenities" :key="amenity.id" class="check">
          <input
            type="checkbox"
            :checked="amenityIds.includes(amenity.id)"
            @change="toggleAmenity(amenity.id)"
          />
          <span>{{ amenity.name }}</span>
        </label>
      </div>

      <div class="step-actions">
        <button v-if="stepIndex > 0" class="btn btn-ghost" type="button" @click="goPrev">← Back</button>
        <span class="grow"></span>
        <button class="btn btn-primary" type="button" :disabled="saving || uploading" @click="saveStep">
          {{ saving || uploading ? 'Saving…' : 'Save & continue →' }}
        </button>
      </div>
    </section>

    <!-- Configurations ---------------------------------------------------- -->
    <section v-show="step === 'configurations'" class="panel">
      <template v-if="isRent">
        <div class="panel-head"><h4>Rent and terms</h4></div>
        <div class="form-grid">
          <label class="field">
            <span class="label">Monthly rent (₹) <span class="req">*</span></span>
            <input v-model="rental.monthly_rent" class="input" :class="{ 'input-error': fieldErrors['rental.monthly_rent'] }" type="number" min="0" required />
            <span v-if="fieldErrors['rental.monthly_rent']" class="field-error">{{ fieldErrors['rental.monthly_rent'] }}</span>
          </label>
          <label class="field">
            <span class="label">Deposit (months of rent)</span>
            <select v-model.number="rental.deposit_months" class="select">
              <option :value="0">Enter an amount instead</option>
              <option v-for="n in 12" :key="n" :value="n">{{ n }} month{{ n > 1 ? 's' : '' }}</option>
            </select>
            <span v-if="rental.deposit_months > 0" class="field-hint">
              Total deposit: {{ formatPrice(Number(rental.monthly_rent) || 0) }} × {{ rental.deposit_months }} =
              <strong>{{ formatPrice(depositTotal) }}</strong>
            </span>
          </label>
          <label v-if="!rental.deposit_months" class="field">
            <span class="label">Security deposit (₹)</span>
            <input v-model="rental.security_deposit" class="input" type="number" min="0" />
          </label>
          <label class="field">
            <span class="label">Maintenance per month (₹)</span>
            <input
              v-model="rental.maintenance_amount"
              class="input"
              type="number"
              min="0"
              :disabled="rental.maintenance_included"
            />
          </label>
          <label class="field">
            <span class="label">Flat available from</span>
            <input v-model="rental.available_from" class="input" type="date" />
          </label>
          <label class="field">
            <span class="label">Furnishing</span>
            <select v-model="rental.furnishing_type" class="select">
              <option v-for="option in store.furnishingOptions" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
          </label>
          <label class="field">
            <span class="label">Preferred tenants</span>
            <select v-model="rental.tenant_preference" class="select">
              <option v-for="option in store.tenantPreferences" :key="option.value" :value="option.value">
                {{ option.label }}
              </option>
            </select>
          </label>
          <label class="field">
            <span class="label">Minimum lease (months)</span>
            <input v-model="rental.min_lease_months" class="input" type="number" min="0" max="120" />
          </label>
          <label class="field">
            <span class="label">Notice period (days)</span>
            <input v-model="rental.notice_period_days" class="input" type="number" min="0" max="365" />
          </label>
        </div>
        <div class="row-wrap mb-2">
          <label class="check">
            <input v-model="rental.maintenance_included" type="checkbox" />
            <span>Maintenance included in the rent</span>
          </label>
          <label class="check">
            <input v-model="rental.pet_allowed" type="checkbox" />
            <span>Pets allowed</span>
          </label>
        </div>
      </template>

      <div class="panel-head">
        <h4>{{ isRent ? 'The unit' : showRera ? 'Unit configurations' : 'Size and price' }}</h4>
        <button v-if="showRera" class="btn btn-outline btn-sm" type="button" @click="addConfiguration">
          + Add configuration
        </button>
      </div>
      <p class="muted small">
        <template v-if="isRent">Describe the flat or house being let.</template>
        <template v-else-if="showRera">
          At least one configuration with a price is required before a project can be published.
        </template>
        <template v-else>Choose the configuration and give the asking price.</template>
      </p>

      <!-- A project lists every configuration and size in one table, saved together. -->
      <template v-if="showRera">
        <div class="config-table">
          <div class="config-row config-head" aria-hidden="true">
            <span>Configuration <span class="req">*</span></span><span>Carpet area (sq.ft.) <span class="req">*</span></span><span>Price (₹) <span class="req">*</span></span>
            <span>Super built-up (sq.ft.)</span><span>Units available</span><span>Availability</span><span></span>
          </div>
          <div v-for="(config, index) in configurations" :key="index" class="config-row">
            <label class="cell">
              <span class="cell-label">Configuration <span class="req">*</span></span>
              <ConfigurationSelect
                :model-value="config.configuration_type"
                any-label="Select configuration"
                required
                :invalid="Boolean(fieldErrors[`configurations[${index}].configuration_type`])"
                @update:model-value="chooseConfiguration(config, $event)"
              />
              <span v-if="config.name && !config.configuration_type" class="tiny muted">Saved as “{{ config.name }}”</span>
            </label>
            <label class="cell">
              <span class="cell-label">Carpet area (sq.ft.) <span class="req">*</span></span>
              <input v-model="config.carpet_area" class="input" :class="{ 'input-error': fieldErrors[`configurations[${index}].carpet_area`] }" type="number" min="0" placeholder="650" required />
            </label>
            <label class="cell">
              <span class="cell-label">Price (₹) <span class="req">*</span></span>
              <input v-model="config.price" class="input" :class="{ 'input-error': fieldErrors[`configurations[${index}].price`] }" type="number" min="0" placeholder="6500000" required />
              <span v-if="Number(config.price) > 0" class="tiny muted">{{ formatPrice(Number(config.price)) }}</span>
            </label>
            <label class="cell">
              <span class="cell-label">Super built-up (sq.ft.)</span>
              <input v-model="config.super_built_up_area" class="input" type="number" min="0" placeholder="Optional" />
            </label>
            <label class="cell">
              <span class="cell-label">Units available</span>
              <input v-model="config.number_of_units" class="input" type="number" min="0" placeholder="Optional" />
            </label>
            <label class="cell">
              <span class="cell-label">Availability</span>
              <select v-model="config.availability" class="select">
                <option value="AVAILABLE">Available</option>
                <option value="COMING_SOON">Coming soon</option>
                <option value="SOLD_OUT">Sold out</option>
              </select>
            </label>
            <div class="cell actions">
              <button class="btn btn-ghost btn-sm" type="button" :title="'Add another size of ' + (config.name || 'this configuration')" @click="duplicateConfiguration(index)">
                + Size
              </button>
              <button v-if="configurations.length > 1" class="btn btn-ghost btn-sm danger" type="button" @click="removeConfiguration(index)">
                Remove
              </button>
            </div>
          </div>
        </div>
        <div class="row-wrap mt-1">
          <button class="btn btn-outline btn-sm" type="button" @click="addConfiguration">+ Add configuration</button>
          <span class="tiny muted">
            Use “+ Size” for another carpet area of the same configuration, e.g. 2 BHK at 600, 700 and 800 sq.ft.
            Super built-up area and units available are optional. Everything is saved together.
          </span>
        </div>
      </template>

      <template v-else>
        <div v-for="(config, index) in configurations" :key="index" class="config card card-pad">
          <div class="row-between mb-1">
            <strong>{{ configurations.length > 1 ? `Configuration ${index + 1}` : 'Details' }}</strong>
            <button
              v-if="configurations.length > 1"
              class="btn btn-ghost btn-sm"
              @click="removeConfiguration(index)"
            >
              Remove
            </button>
          </div>

          <div class="form-grid">
            <label class="field">
              <span class="label">Configuration <span class="req">*</span></span>
              <ConfigurationSelect
                :model-value="config.configuration_type"
                any-label="Select configuration"
                required
                :invalid="Boolean(fieldErrors[`configurations[${index}].configuration_type`])"
                @update:model-value="chooseConfiguration(config, $event)"
              />
              <!-- A listing posted before the master list keeps its old name until changed. -->
              <span v-if="config.name && !config.configuration_type" class="tiny muted">Saved as “{{ config.name }}”</span>
            </label>
            <label v-if="!isRent" class="field">
              <span class="label">Price (₹) <span class="req">*</span></span>
              <input v-model="config.price" class="input" :class="{ 'input-error': fieldErrors[`configurations[${index}].price`] }" type="number" min="0" required />
              <span v-if="fieldErrors[`configurations[${index}].price`]" class="field-error">Enter the price</span>
            </label>
            <label class="field">
              <span class="label">Carpet area (sq.ft.)</span>
              <input v-model="config.carpet_area" class="input" type="number" min="0" />
            </label>
            <label class="field">
              <span class="label">Built-up area (sq.ft.)</span>
              <input v-model="config.built_up_area" class="input" type="number" min="0" />
            </label>
            <label class="field">
              <span class="label">Super built-up (sq.ft.)</span>
              <input v-model="config.super_built_up_area" class="input" type="number" min="0" />
            </label>
            <!-- A BHK says its bedrooms and a plot has none; for a villa,
                 bungalow or other independent home they are optional. -->
            <label v-if="configurationKind(config) === 'INDEPENDENT' || (!config.configuration_type && config.name)" class="field">
              <span class="label">Bedrooms <span class="muted">(optional)</span></span>
              <input v-model="config.bedrooms" class="input" type="number" min="0" max="20" />
            </label>
            <label v-if="configurationKind(config) !== 'PLOT'" class="field">
              <span class="label">Bathrooms</span>
              <input v-model="config.bathrooms" class="input" type="number" min="0" max="20" />
            </label>
            <label v-if="configurationKind(config) !== 'PLOT'" class="field">
              <span class="label">Balconies</span>
              <input v-model="config.balconies" class="input" type="number" min="0" max="20" />
            </label>
            <label v-if="showRera" class="field">
              <span class="label">Units available</span>
              <input v-model="config.number_of_units" class="input" type="number" min="0" />
            </label>
            <label v-if="!isRent" class="field">
              <span class="label">Availability</span>
              <select v-model="config.availability" class="select">
                <option value="AVAILABLE">Available</option>
                <option value="COMING_SOON">Coming soon</option>
                <option value="SOLD_OUT">Sold out</option>
              </select>
            </label>
          </div>
        </div>
      </template>

      <div class="step-actions">
        <button v-if="stepIndex > 0" class="btn btn-ghost" type="button" @click="goPrev">← Back</button>
        <span class="grow"></span>
        <button class="btn btn-primary" type="button" :disabled="saving || uploading" @click="saveStep">
          {{ saving || uploading ? 'Saving…' : 'Save & continue →' }}
        </button>
      </div>
    </section>

    <!-- RERA -------------------------------------------------------------- -->
    <section v-show="step === 'rera'" class="panel">
      <div class="panel-head"><h4>RERA registration</h4></div>
      <p class="muted small">
        Buyers filter on RERA-verified projects. An administrator checks these details before the
        listing is marked verified.
      </p>

      <div class="form-grid">
        <label class="field">
          <span class="label">Registration number <span class="req">*</span></span>
          <input v-model="rera.registration_number" class="input" :class="{ 'input-error': fieldErrors['rera.registration_number'] }" placeholder="P52100000000" />
        </label>
        <label class="field">
          <span class="label">Authority</span>
          <input v-model="rera.authority" class="input" placeholder="MahaRERA" />
        </label>
        <label class="field">
          <span class="label">Registration date</span>
          <input v-model="rera.registration_date" class="input" type="date" />
        </label>
        <label class="field">
          <span class="label">Declared completion date</span>
          <input v-model="rera.completion_date" class="input" type="date" />
        </label>
      </div>

      <div v-if="property?.rera_details" class="alert alert-info tiny">
        Current verification status:
        <strong>{{ humanise(property.rera_details.verification_status) }}</strong>
        <template v-if="property.rera_details.verified_at">
          (updated {{ formatDate(property.rera_details.verified_at) }})
        </template>
      </div>

      <div class="panel-head mt-3"><h4>Search engine details</h4></div>
      <label class="field">
        <span class="label">Meta title</span>
        <input v-model="form.meta_title" class="input" maxlength="300" />
        <span class="field-hint">Left blank, one is generated from the project and location.</span>
      </label>
      <label class="field">
        <span class="label">Meta description</span>
        <textarea v-model="form.meta_description" class="textarea" rows="3" maxlength="500"></textarea>
      </label>

      <div class="step-actions">
        <button v-if="stepIndex > 0" class="btn btn-ghost" type="button" @click="goPrev">← Back</button>
        <span class="grow"></span>
        <button class="btn btn-primary" type="button" :disabled="saving || uploading" @click="saveStep">
          {{ saving || uploading ? 'Saving…' : 'Save & continue →' }}
        </button>
      </div>
    </section>

    <!-- Media ------------------------------------------------------------- -->
    <section v-show="step === 'media'" class="panel">
      <template v-if="!isEdit">
        <p class="small muted">
          Choose photos and documents now. They are uploaded when you save or submit the listing.
        </p>
        <div class="panel-head"><h4>Photos <span class="req-text">*</span></h4></div>
        <p class="tiny muted mb-1">At least one property or society photo is required <span class="req-text">*</span>. A floor plan or map alone is not enough.</p>
        <div class="uploaders">
          <label v-for="type in MEDIA_TYPES" :key="type.value" class="uploader">
            <input type="file" accept="image/jpeg,image/png,image/webp" @change="queueFile($event, 'media', type.value)" />
            <span class="uploader-icon" aria-hidden="true">＋</span>
            <span class="tiny">{{ type.label }}</span>
          </label>
        </div>
        <p class="tiny muted">JPG, PNG or WEBP up to 5 MB each.</p>
        <div class="panel-head mt-2"><h4>Documents</h4></div>
        <div class="uploaders">
          <label v-for="type in DOC_TYPES" :key="type.value" class="uploader">
            <input type="file" accept="application/pdf" @change="queueFile($event, 'doc', type.value)" />
            <span class="uploader-icon" aria-hidden="true">＋</span>
            <span class="tiny">{{ type.label }}</span>
          </label>
        </div>
        <p class="tiny muted">PDF up to 20 MB each.</p>
      </template>

      <div v-if="pendingFiles.length" class="mt-2">
        <div class="panel-head"><h4>Waiting to upload ({{ pendingFiles.length }})</h4></div>
        <ul class="pending">
          <li v-for="item in pendingFiles" :key="item.id">
            <img v-if="item.preview" :src="item.preview" alt="" />
            <span class="grow small">{{ item.file.name }} <span class="tiny muted">· {{ item.label }}</span></span>
            <button class="btn btn-ghost btn-sm danger" type="button" @click="unqueueFile(item)">Remove</button>
          </li>
        </ul>
        <button v-if="isEdit" class="btn btn-outline btn-sm" :disabled="uploading" @click="uploadPending(propertyId)">
          Retry upload
        </button>
      </div>

      <template v-if="isEdit">
        <div class="panel-head">
          <h4>Photos <span class="req-text">*</span></h4>
          <span v-if="uploading" class="tiny muted">Uploading…</span>
        </div>
        <p class="tiny muted mb-1">At least one property or society photo is required <span class="req-text">*</span>. A floor plan or map alone is not enough.</p>

        <div class="uploaders">
          <label v-for="type in MEDIA_TYPES" :key="type.value" class="uploader">
            <input type="file" accept="image/jpeg,image/png,image/webp" @change="uploadMedia($event, type.value)" />
            <span class="uploader-icon" aria-hidden="true">＋</span>
            <span class="tiny">{{ type.label }}</span>
          </label>
        </div>
        <p class="tiny muted">JPG, PNG or WEBP up to 5 MB each.</p>

        <div v-if="media.length" class="media-grid mt-2">
          <figure v-for="item in media" :key="item.id" class="media-item">
            <img :src="item.file_url" :alt="item.media_type" loading="lazy" />
            <figcaption>
              <span class="tiny">{{ humanise(item.media_type) }}</span>
              <span v-if="item.is_cover_image" class="badge badge-featured">Cover</span>
              <span v-if="item.pending_review" class="badge badge-warning" title="Shown on the website once your changes are approved">Waiting for approval</span>
            </figcaption>
            <div class="media-actions">
              <button v-if="!item.is_cover_image" class="btn btn-ghost btn-sm" @click="setCover(item)">
                Make cover
              </button>
              <button class="btn btn-ghost btn-sm danger" @click="deleteMedia(item)">Delete</button>
            </div>
          </figure>
        </div>

        <hr class="divider" />

        <div class="panel-head"><h4>Documents</h4></div>
        <div class="uploaders">
          <label v-for="type in DOC_TYPES" :key="type.value" class="uploader">
            <input type="file" accept="application/pdf" @change="uploadDocument($event, type.value)" />
            <span class="uploader-icon" aria-hidden="true">＋</span>
            <span class="tiny">{{ type.label }}</span>
          </label>
        </div>
        <p class="tiny muted">PDF up to 20 MB each.</p>

        <ul v-if="documents.length" class="doc-list mt-2">
          <li v-for="doc in documents" :key="doc.id">
            <span class="grow">
              <strong>{{ doc.name }}</strong>
              <span class="tiny muted"> · {{ humanise(doc.doc_type) }}</span>
            </span>
            <span class="tiny muted">{{ doc.download_count }} download(s)</span>
            <button class="btn btn-ghost btn-sm danger" @click="deleteDocument(doc)">Delete</button>
          </li>
        </ul>
      </template>

      <div class="step-actions">
        <button v-if="stepIndex > 0" class="btn btn-ghost" type="button" @click="goPrev">← Back</button>
        <span class="grow"></span>
        <button class="btn btn-primary" type="button" :disabled="saving || uploading" @click="saveStep">
          {{ saving || uploading ? 'Saving…' : 'Save & continue →' }}
        </button>
      </div>
    </section>

    <!-- Review ------------------------------------------------------------ -->
    <section v-show="step === 'review'" class="panel">
      <div class="panel-head"><h4>Before you submit</h4></div>
      <ul class="checklist">
        <li :class="{ done: form.name && form.city_id && form.locality_id }">
          Title and location
        </li>
        <li v-if="isRent" :class="{ done: Number(rental.monthly_rent) > 0 }">The monthly rent</li>
        <li v-else :class="{ done: configurations.some((c) => hasConfiguration(c) && Number(c.price) > 0) }">
          The size and price
        </li>
        <li :class="{ done: Boolean(form.address) }">The address</li>
        <li :class="{ done: wordCount(form.description) >= MIN_WORDS.property }">A description of at least {{ MIN_WORDS.property }} words</li>
        <li :class="{ done: !checkStep('media').length }">At least one property or society photo</li>
        <li v-if="isBroker" :class="{ done: Boolean(form.brokerage_details.trim()) }">Your brokerage</li>
        <li v-if="showRera" :class="{ done: Boolean(rera.registration_number) }">
          RERA registration number
        </li>
      </ul>

      <div v-if="statusHistory.length" class="mt-3">
        <div class="panel-head"><h4>Approval history</h4></div>
        <ul class="history">
          <li v-for="entry in statusHistory" :key="entry.id">
            <span class="badge" :class="`badge-${STATUS_VARIANT[entry.to_status] || 'neutral'}`">
              {{ humanise(entry.to_status) }}
            </span>
            <span class="tiny muted">{{ entry.created_at }}</span>
            <span v-if="entry.remarks" class="small">{{ entry.remarks }}</span>
          </li>
        </ul>
      </div>

      <p v-if="!auth.isAdmin" class="small muted mt-3 mb-0">
        After you submit, our team reviews the listing. It becomes visible to others once approved.
      </p>
      <div class="step-actions">
        <button class="btn btn-ghost" type="button" @click="goPrev">← Back</button>
        <span class="grow"></span>
        <button
          v-if="!isSubmitted"
          class="btn btn-outline"
          type="button"
          :disabled="saving || uploading || submitting"
          @click="save()"
        >
          {{ saving && !submitting ? 'Saving…' : isPublished ? 'Save changes' : 'Save as draft' }}
        </button>
        <button
          class="btn btn-primary"
          type="button"
          :disabled="saving || uploading || submitting || isSubmitted || isPublished"
          @click="submitForReview"
        >
          <template v-if="isPublished">{{ pendingRevision ? '✓ Changes sent for review' : '✓ Published' }}</template>
          <template v-else-if="isSubmitted">✓ Submitted for review</template>
          <template v-else-if="submitting">{{ auth.isAdmin ? 'Publishing…' : 'Saving and submitting…' }}</template>
          <template v-else>{{ auth.isAdmin ? 'Publish' : 'Submit for review' }}</template>
        </button>
      </div>
      <p v-if="isSubmitted" class="small muted mt-2 mb-0 submitted-note">
        Your listing is with our team for review. You will be notified when it is approved, or told what to fix.
        <RouterLink :to="listRoute">Back to my listings</RouterLink>
      </p>
    </section>
  </div>
</template>

<style scoped>
.uppercase { text-transform: uppercase; }
.purpose-toggle { display: inline-flex; gap: 4px; padding: 4px; background: var(--ink-100); border-radius: var(--radius); }
.purpose { padding: 8px 22px; border: 0; border-radius: var(--radius-sm); background: none; font-weight: 600; color: var(--ink-600); cursor: pointer; }
.purpose.active { background: var(--white); color: var(--brand-800); box-shadow: var(--shadow-sm); }
.purpose:disabled { cursor: not-allowed; }
.steps {
  display: flex;
  gap: 4px;
  margin-bottom: 16px;
  padding: 4px;
  background: var(--ink-100);
  border-radius: var(--radius);
  overflow-x: auto;
}
.step {
  padding: 8px 15px;
  border: 0;
  border-radius: var(--radius-sm);
  background: none;
  font-size: 0.86rem;
  font-weight: 600;
  color: var(--ink-600);
  cursor: pointer;
  white-space: nowrap;
}
.step.active { background: var(--white); color: var(--brand-800); box-shadow: var(--shadow-sm); }
.step.problem { color: var(--danger-600); }
.step.problem::after { content: ' !'; }
.step-hint { margin: -8px 0 14px; }
.submitted-note { text-align: right; }
.pending-head { display: flex; gap: 12px; align-items: flex-start; justify-content: space-between; }
.pending-box summary { cursor: pointer; font-weight: 600; }
.pending-box :deep(.changes) { background: var(--white); border-radius: var(--radius-sm); }
.step-actions { display: flex; align-items: center; gap: 8px; margin-top: 22px; padding-top: 16px; border-top: 1px solid var(--ink-100); }
.problems ul { margin: 6px 0 0; padding-left: 18px; }
.problems li { margin: 2px 0; }
.problems .link { background: none; border: 0; padding: 0; color: inherit; font-weight: 700; text-decoration: underline; cursor: pointer; }

.amenity-grid { display: grid; grid-template-columns: repeat(auto-fit, minmax(200px, 1fr)); gap: 4px 16px; }

.config { margin-bottom: 14px; background: var(--ink-50); }
.config-table { display: flex; flex-direction: column; gap: 8px; }
.config-row {
  display: grid; grid-template-columns: 1.1fr 1fr 1.2fr 1fr 0.8fr 1fr auto; gap: 8px; align-items: start;
  padding: 10px; border-radius: var(--radius); background: var(--ink-50);
}
.config-head { background: none; padding: 0 10px; font-size: 0.74rem; font-weight: 700; color: var(--ink-600); text-transform: uppercase; letter-spacing: 0.02em; }
.cell { display: flex; flex-direction: column; gap: 2px; min-width: 0; }
.req-text, .config-head .req, .cell-label .req { color: var(--danger-600); }
.cell-label { display: none; font-size: 0.76rem; font-weight: 600; color: var(--ink-600); }
.cell.actions { flex-direction: row; gap: 4px; align-items: center; }
.pending { list-style: none; margin: 0 0 10px; padding: 0; display: flex; flex-direction: column; gap: 6px; }
.pending li { display: flex; align-items: center; gap: 10px; padding: 6px 10px; border: 1px solid var(--ink-100); border-radius: var(--radius); }
.pending img { width: 48px; height: 36px; object-fit: cover; border-radius: 4px; }
@media (max-width: 900px) {
  .config-head { display: none; }
  .config-row { grid-template-columns: 1fr 1fr; }
  .cell-label { display: block; }
}

.uploaders { display: flex; gap: 10px; flex-wrap: wrap; }
.uploader {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 4px;
  width: 118px;
  height: 84px;
  border: 1px dashed var(--ink-300);
  border-radius: var(--radius);
  cursor: pointer;
  text-align: center;
  padding: 6px;
  transition: all var(--transition);
}
.uploader:hover { border-color: var(--brand-500); background: var(--brand-50); }
.uploader input { display: none; }
.uploader-icon { font-size: 1.2rem; color: var(--brand-600); }

.media-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(180px, 1fr)); gap: 14px; }
.media-item { margin: 0; border: 1px solid var(--ink-200); border-radius: var(--radius); overflow: hidden; background: var(--white); }
.media-item img { width: 100%; height: 118px; object-fit: cover; }
.media-item figcaption { display: flex; align-items: center; justify-content: space-between; gap: 6px; padding: 7px 9px; }
.media-actions { display: flex; gap: 2px; padding: 0 5px 7px; }

.doc-list { list-style: none; margin: 0; padding: 0; display: grid; gap: 8px; }
.doc-list li { display: flex; align-items: center; gap: 10px; padding: 10px 12px; border: 1px solid var(--ink-200); border-radius: var(--radius); }

.checklist { list-style: none; margin: 0; padding: 0; display: grid; gap: 10px; }
.checklist li { display: flex; align-items: center; gap: 10px; color: var(--ink-600); }
.checklist li::before {
  content: '○';
  width: 20px; height: 20px;
  display: grid; place-items: center;
  border-radius: 50%;
  background: var(--ink-100);
  color: var(--ink-400);
  font-size: 0.7rem;
}
.checklist li.done { color: var(--ink-800); }
.checklist li.done::before { content: '✓'; background: var(--success-100); color: var(--success-600); font-weight: 800; }

.history { list-style: none; margin: 0; padding: 0; display: grid; gap: 9px; }
.history li { display: flex; align-items: center; gap: 10px; flex-wrap: wrap; }

.danger { color: var(--danger-600); }
</style>
