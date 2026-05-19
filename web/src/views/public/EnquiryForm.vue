<script setup>
import { ref, reactive, watch, onMounted } from 'vue'
import client from '@/api/client.js'

const submitted = ref(false)
const loading = ref(false)
const error = ref('')
const sites = ref([])
const allActivities = ref([])
const siteActivityIds = ref(new Set())
const loadingSiteActivities = ref(false)
const formInfo = ref(null)
const termsUrl = ref(null)

const ORG_TYPES = [
  'Scouting',
  'Guiding',
  'Other youth organisation',
  'School / Education',
  'Business / Team building',
  'Birthday party',
  'Other',
]

const SECTIONS = ['Squirrels', 'Beavers', 'Cubs', 'Scouts', 'Explorers', 'Network', 'Other']

const form = reactive({
  contact_name: '',
  contact_email: '',
  contact_phone: '',
  group_name: '',
  organisation_type: '',
  section: '',
  participant_count: '',
  site_id: '',
  activity_ids: [],
  requested_date: '',
  preferred_time: '',
  multi_day: false,
  end_date: '',
  end_time: '',
  date_flexible: false,
  notes: '',
  terms_accepted: false,
})

watch(() => form.site_id, async (siteID) => {
  form.activity_ids = []
  siteActivityIds.value = new Set()
  if (!siteID) return
  loadingSiteActivities.value = true
  try {
    const { data } = await client.get('/activities', { params: { site_id: siteID } })
    siteActivityIds.value = new Set((data ?? []).map(a => a.id))
  } catch {
    // leave empty — all activities shown as unavailable
  } finally {
    loadingSiteActivities.value = false
  }
})

watch(() => form.multi_day, (val) => {
  if (!val) {
    form.end_date = ''
    form.end_time = ''
  }
})

onMounted(async () => {
  try {
    const [activitiesRes, sitesRes, settingsRes] = await Promise.all([
      client.get('/activities'),
      client.get('/sites'),
      client.get('/settings'),
    ])
    allActivities.value = activitiesRes.data ?? []
    sites.value = sitesRes.data ?? []
    formInfo.value = settingsRes.data?.enquiry_form_info ?? null
    termsUrl.value = settingsRes.data?.terms_url ?? null
  } catch {
    // Non-fatal — form still works without these
  }
})

function isActivityAvailable(id) {
  if (!form.site_id || loadingSiteActivities.value) return false
  return siteActivityIds.value.has(id)
}

async function submit() {
  if (termsUrl.value && !form.terms_accepted) {
    error.value = 'Please accept the terms and conditions to continue.'
    return
  }
  error.value = ''
  loading.value = true
  try {
    await client.post('/enquiries', {
      contact_name: form.contact_name,
      contact_email: form.contact_email,
      contact_phone: form.contact_phone || null,
      group_name: form.group_name,
      organisation_type: form.organisation_type || null,
      section: form.section || null,
      participant_count: Number(form.participant_count),
      site_id: form.site_id || null,
      activity_ids: form.activity_ids,
      requested_date: form.requested_date,
      preferred_time: form.preferred_time,
      end_date: form.multi_day ? (form.end_date || null) : null,
      end_time: form.multi_day ? (form.end_time || null) : null,
      date_flexible: form.date_flexible,
      notes: form.notes || null,
    })
    submitted.value = true
  } catch {
    error.value = 'Something went wrong submitting your enquiry. Please try again.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div>
    <div class="mb-8">
      <h1 class="text-3xl font-semibold text-gray-900">Book an activity</h1>
      <p class="mt-2 text-gray-600">
        Fill in the form below and we'll be in touch once we've confirmed instructor availability.
      </p>
    </div>

    <!-- Configurable info block -->
    <div v-if="formInfo" class="mb-8 bg-blue-50 border border-blue-200 rounded-lg p-5">
      <p class="text-sm text-blue-900 whitespace-pre-wrap">{{ formInfo }}</p>
    </div>

    <div v-if="submitted" class="bg-green-50 border border-green-200 rounded-lg p-6">
      <h2 class="text-base font-semibold text-green-900">Enquiry received!</h2>
      <p class="mt-1 text-sm text-green-800">
        Thank you. We'll review your enquiry and contact you at {{ form.contact_email }}.
        A confirmation has been sent to your email address.
      </p>
    </div>

    <form v-else class="space-y-6" @submit.prevent="submit">
      <!-- Contact details -->
      <fieldset class="space-y-4">
        <legend class="text-sm font-semibold text-gray-900 uppercase tracking-wide">Your details</legend>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label for="contact_name" class="block text-sm font-medium text-gray-700 mb-1">
              Full name <span class="text-red-500">*</span>
            </label>
            <input
              id="contact_name"
              v-model="form.contact_name"
              type="text"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
            />
          </div>
          <div>
            <label for="contact_email" class="block text-sm font-medium text-gray-700 mb-1">
              Email address <span class="text-red-500">*</span>
            </label>
            <input
              id="contact_email"
              v-model="form.contact_email"
              type="email"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
            />
          </div>
        </div>

        <div>
          <label for="contact_phone" class="block text-sm font-medium text-gray-700 mb-1">
            Phone number <span class="text-gray-400">(optional)</span>
          </label>
          <input
            id="contact_phone"
            v-model="form.contact_phone"
            type="tel"
            class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
          />
        </div>
      </fieldset>

      <!-- Group details -->
      <fieldset class="space-y-4">
        <legend class="text-sm font-semibold text-gray-900 uppercase tracking-wide">Group details</legend>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label for="group_name" class="block text-sm font-medium text-gray-700 mb-1">
              Group / organisation name <span class="text-red-500">*</span>
            </label>
            <input
              id="group_name"
              v-model="form.group_name"
              type="text"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
            />
          </div>
          <div>
            <label for="organisation_type" class="block text-sm font-medium text-gray-700 mb-1">
              Organisation type <span class="text-gray-400">(optional)</span>
            </label>
            <select
              id="organisation_type"
              v-model="form.organisation_type"
              class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
            >
              <option value="">Select…</option>
              <option v-for="t in ORG_TYPES" :key="t" :value="t">{{ t }}</option>
            </select>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label for="section" class="block text-sm font-medium text-gray-700 mb-1">
              Section <span class="text-gray-400">(optional)</span>
            </label>
            <select
              id="section"
              v-model="form.section"
              class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
            >
              <option value="">Select…</option>
              <option v-for="s in SECTIONS" :key="s" :value="s">{{ s }}</option>
            </select>
          </div>
          <div>
            <label for="participant_count" class="block text-sm font-medium text-gray-700 mb-1">
              Number of participants <span class="text-red-500">*</span>
            </label>
            <input
              id="participant_count"
              v-model="form.participant_count"
              type="number"
              min="1"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
            />
          </div>
        </div>
      </fieldset>

      <!-- Activity & scheduling -->
      <fieldset class="space-y-4">
        <legend class="text-sm font-semibold text-gray-900 uppercase tracking-wide">Activity & scheduling</legend>

        <!-- Site selector -->
        <div v-if="sites.length">
          <label for="site_id" class="block text-sm font-medium text-gray-700 mb-1">
            Site <span class="text-red-500">*</span>
          </label>
          <select
            id="site_id"
            v-model="form.site_id"
            required
            class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
          >
            <option value="">Select a site…</option>
            <option v-for="s in sites" :key="s.id" :value="s.id">{{ s.name }}</option>
          </select>
        </div>

        <!-- Activities — always shown, enabled/disabled per site selection -->
        <div v-if="allActivities.length">
          <p class="block text-sm font-medium text-gray-700 mb-2">
            Activities <span class="text-gray-400 font-normal">(select all that apply)</span>
          </p>
          <p v-if="!form.site_id" class="text-xs text-gray-500 mb-2 italic">
            Select a site above to see which activities are available there.
          </p>
          <p v-else-if="loadingSiteActivities" class="text-sm text-gray-400">Loading activities…</p>
          <div v-else class="space-y-2">
            <label
              v-for="a in allActivities"
              :key="a.id"
              class="flex items-start gap-3 p-3 border rounded-md"
              :class="isActivityAvailable(a.id)
                ? ['border-gray-200 cursor-pointer hover:bg-gray-50', form.activity_ids.includes(a.id) ? 'border-gray-900 bg-gray-50' : '']
                : ['border-gray-100 bg-gray-50 cursor-not-allowed opacity-50']"
            >
              <input
                v-model="form.activity_ids"
                type="checkbox"
                :value="a.id"
                :disabled="!isActivityAvailable(a.id)"
                class="mt-0.5 h-4 w-4 rounded border-gray-300 text-gray-900 focus:ring-gray-900"
              />
              <div>
                <span class="text-sm font-medium" :class="isActivityAvailable(a.id) ? 'text-gray-900' : 'text-gray-400'">{{ a.name }}</span>
                <span v-if="a.description" class="block text-xs mt-0.5" :class="isActivityAvailable(a.id) ? 'text-gray-500' : 'text-gray-400'">{{ a.description }}</span>
                <span v-if="form.site_id && !isActivityAvailable(a.id)" class="block text-xs text-gray-400 italic mt-0.5">Not available at this site</span>
              </div>
            </label>
          </div>
        </div>

        <!-- Dates and times -->
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label for="requested_date" class="block text-sm font-medium text-gray-700 mb-1">
              {{ form.multi_day ? 'Arrival date' : 'Preferred date' }} <span class="text-red-500">*</span>
            </label>
            <input
              id="requested_date"
              v-model="form.requested_date"
              type="date"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
            />
          </div>
          <div>
            <label for="preferred_time" class="block text-sm font-medium text-gray-700 mb-1">
              {{ form.multi_day ? 'Arrival time' : 'Preferred start time' }} <span class="text-red-500">*</span>
            </label>
            <input
              id="preferred_time"
              v-model="form.preferred_time"
              type="time"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
            />
          </div>
        </div>

        <!-- Multi-day toggle -->
        <div class="flex items-start gap-3">
          <input
            id="multi_day"
            v-model="form.multi_day"
            type="checkbox"
            class="mt-0.5 h-4 w-4 rounded border-gray-300 text-gray-900 focus:ring-gray-900"
          />
          <div>
            <label for="multi_day" class="text-sm font-medium text-gray-700">Multi-day visit (e.g. camping or residential)</label>
            <p class="text-xs text-gray-500 mt-0.5">
              Tick this if your visit spans more than one day. We'll arrange activity timing once we've confirmed the booking.
            </p>
          </div>
        </div>

        <!-- Departure date/time — shown only for multi-day -->
        <div v-if="form.multi_day" class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label for="end_date" class="block text-sm font-medium text-gray-700 mb-1">
              Departure date <span class="text-red-500">*</span>
            </label>
            <input
              id="end_date"
              v-model="form.end_date"
              type="date"
              :min="form.requested_date || undefined"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
            />
          </div>
          <div>
            <label for="end_time" class="block text-sm font-medium text-gray-700 mb-1">
              Departure time <span class="text-gray-400">(optional)</span>
            </label>
            <input
              id="end_time"
              v-model="form.end_time"
              type="time"
              class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
            />
          </div>
        </div>

        <div class="flex items-start gap-3">
          <input
            id="date_flexible"
            v-model="form.date_flexible"
            type="checkbox"
            class="mt-0.5 h-4 w-4 rounded border-gray-300 text-gray-900 focus:ring-gray-900"
          />
          <div>
            <label for="date_flexible" class="text-sm font-medium text-gray-700">Date / time is flexible</label>
            <p class="text-xs text-gray-500 mt-0.5">
              Tick this if you're happy for us to suggest an alternative date or time to maximise instructor availability.
            </p>
          </div>
        </div>
      </fieldset>

      <!-- Notes -->
      <div>
        <label for="notes" class="block text-sm font-medium text-gray-700 mb-1">
          Additional notes <span class="text-gray-400">(optional)</span>
        </label>
        <textarea
          id="notes"
          v-model="form.notes"
          rows="4"
          placeholder="Any accessibility requirements, special requests, etc."
          class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900 resize-none"
        />
      </div>

      <!-- Terms & conditions -->
      <div v-if="termsUrl" class="flex items-start gap-3">
        <input
          id="terms_accepted"
          v-model="form.terms_accepted"
          type="checkbox"
          class="mt-0.5 h-4 w-4 rounded border-gray-300 text-gray-900 focus:ring-gray-900"
        />
        <label for="terms_accepted" class="text-sm text-gray-700">
          I have read and agree to the
          <a :href="termsUrl" target="_blank" rel="noopener noreferrer" class="underline hover:text-gray-900">terms and conditions</a>
          <span class="text-red-500">*</span>
        </label>
      </div>

      <p v-if="error" class="text-sm text-red-600">{{ error }}</p>

      <div>
        <button
          type="submit"
          :disabled="loading"
          class="bg-gray-900 text-white text-sm font-medium px-6 py-2.5 rounded-md hover:bg-gray-800 transition-colors disabled:opacity-50"
        >
          {{ loading ? 'Submitting…' : 'Submit enquiry' }}
        </button>
        <p class="mt-2 text-xs text-gray-400"><span class="text-red-500">*</span> Required field</p>
      </div>
    </form>
  </div>
</template>
