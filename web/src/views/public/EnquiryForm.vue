<script setup>
import { ref, reactive, computed, watch, onMounted } from 'vue'
import client from '@/api/client.js'

const submitted = ref(false)
const loading = ref(false)
const error = ref('')
const sites = ref([])
const allActivities = ref([])
const siteActivities = ref([])
const loadingSiteActivities = ref(false)
const formInfo = ref(null)

const SECTIONS = ['Squirrels', 'Beavers', 'Cubs', 'Scouts', 'Explorers', 'Network', 'Other']

const form = reactive({
  contact_name: '',
  contact_email: '',
  contact_phone: '',
  group_name: '',
  section: '',
  participant_count: '',
  site_id: '',
  activity_ids: [],
  requested_date: '',
  preferred_time: '',
  date_flexible: false,
  notes: '',
})

const activities = computed(() => form.site_id ? siteActivities.value : allActivities.value)

watch(() => form.site_id, async (siteID) => {
  form.activity_ids = []
  if (!siteID) return
  loadingSiteActivities.value = true
  try {
    const { data } = await client.get('/activities', { params: { site_id: siteID } })
    siteActivities.value = data ?? []
  } catch {
    siteActivities.value = []
  } finally {
    loadingSiteActivities.value = false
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
  } catch {
    // Non-fatal — form still works without these
  }
})

async function submit() {
  error.value = ''
  loading.value = true
  try {
    await client.post('/enquiries', {
      ...form,
      participant_count: Number(form.participant_count),
      section: form.section || null,
      site_id: form.site_id || null,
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
            <label for="contact_name" class="block text-sm font-medium text-gray-700 mb-1">Full name</label>
            <input
              id="contact_name"
              v-model="form.contact_name"
              type="text"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
            />
          </div>
          <div>
            <label for="contact_email" class="block text-sm font-medium text-gray-700 mb-1">Email address</label>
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
            <label for="group_name" class="block text-sm font-medium text-gray-700 mb-1">Group / organisation name</label>
            <input
              id="group_name"
              v-model="form.group_name"
              type="text"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
            />
          </div>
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
        </div>

        <div>
          <label for="participant_count" class="block text-sm font-medium text-gray-700 mb-1">Number of participants</label>
          <input
            id="participant_count"
            v-model="form.participant_count"
            type="number"
            min="1"
            required
            class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
          />
        </div>
      </fieldset>

      <!-- Activity & scheduling -->
      <fieldset class="space-y-4">
        <legend class="text-sm font-semibold text-gray-900 uppercase tracking-wide">Activity & scheduling</legend>

        <!-- Site selector -->
        <div v-if="sites.length">
          <label for="site_id" class="block text-sm font-medium text-gray-700 mb-1">
            Site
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

        <!-- Activities (filtered by site when one is selected) -->
        <div v-if="form.site_id && loadingSiteActivities" class="text-sm text-gray-400">
          Loading activities…
        </div>
        <div v-else-if="activities.length">
          <p class="block text-sm font-medium text-gray-700 mb-2">
            Activities <span class="text-gray-400 font-normal">(select all that apply)</span>
          </p>
          <div v-if="form.site_id && activities.length === 0" class="text-sm text-gray-500">
            No activities are available at this site.
          </div>
          <div v-else class="space-y-2">
            <label
              v-for="a in activities"
              :key="a.id"
              class="flex items-start gap-3 p-3 border border-gray-200 rounded-md cursor-pointer hover:bg-gray-50"
              :class="{ 'border-gray-900 bg-gray-50': form.activity_ids.includes(a.id) }"
            >
              <input
                v-model="form.activity_ids"
                type="checkbox"
                :value="a.id"
                class="mt-0.5 h-4 w-4 rounded border-gray-300 text-gray-900 focus:ring-gray-900"
              />
              <div>
                <span class="text-sm font-medium text-gray-900">{{ a.name }}</span>
                <span v-if="a.description" class="block text-xs text-gray-500 mt-0.5">{{ a.description }}</span>
              </div>
            </label>
          </div>
        </div>

        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label for="requested_date" class="block text-sm font-medium text-gray-700 mb-1">Preferred date</label>
            <input
              id="requested_date"
              v-model="form.requested_date"
              type="date"
              required
              class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
            />
          </div>
          <div>
            <label for="preferred_time" class="block text-sm font-medium text-gray-700 mb-1">Preferred start time</label>
            <input
              id="preferred_time"
              v-model="form.preferred_time"
              type="time"
              required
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

      <p v-if="error" class="text-sm text-red-600">{{ error }}</p>

      <button
        type="submit"
        :disabled="loading"
        class="bg-gray-900 text-white text-sm font-medium px-6 py-2.5 rounded-md hover:bg-gray-800 transition-colors disabled:opacity-50"
      >
        {{ loading ? 'Submitting…' : 'Submit enquiry' }}
      </button>
    </form>
  </div>
</template>
