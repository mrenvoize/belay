<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import client from '@/api/client.js'

const route = useRoute()
const enquiry = ref(null)
const loading = ref(true)
const actionLoading = ref(false)
const error = ref('')

onMounted(async () => {
  try {
    const { data } = await client.get(`/admin/enquiries/${route.params.id}`)
    enquiry.value = data
  } catch {
    error.value = 'Failed to load enquiry.'
  } finally {
    loading.value = false
  }
})

async function canvass() {
  actionLoading.value = true
  try {
    const { data } = await client.post(`/admin/enquiries/${route.params.id}/canvass`)
    enquiry.value = data
  } finally {
    actionLoading.value = false
  }
}

async function confirm() {
  actionLoading.value = true
  try {
    const { data } = await client.post(`/admin/enquiries/${route.params.id}/confirm`)
    enquiry.value = data
  } finally {
    actionLoading.value = false
  }
}

async function decline() {
  if (!window.confirm('Decline this enquiry?')) return
  actionLoading.value = true
  try {
    const { data } = await client.post(`/admin/enquiries/${route.params.id}/decline`)
    enquiry.value = data
  } finally {
    actionLoading.value = false
  }
}

const responseCount = computed(() =>
  enquiry.value?.polls?.filter(p => p.status === 'responded').length ?? 0
)
const availableCount = computed(() =>
  enquiry.value?.polls?.filter(p => p.response?.response === 'available').length ?? 0
)

const statusColour = {
  new:        'bg-gray-100 text-gray-700',
  canvassing: 'bg-blue-100 text-blue-700',
  staffable:  'bg-green-100 text-green-700',
  confirmed:  'bg-emerald-100 text-emerald-700',
  declined:   'bg-red-100 text-red-700',
  cancelled:  'bg-gray-100 text-gray-500',
}

const pollStatusColour = {
  pending:   'text-gray-400',
  sent:      'text-blue-600',
  responded: 'text-green-600',
  expired:   'text-red-400',
}
</script>

<template>
  <div>
    <div v-if="loading" class="text-sm text-gray-400">Loading…</div>
    <div v-else-if="error" class="text-sm text-red-600">{{ error }}</div>

    <template v-else-if="enquiry">
      <!-- Header -->
      <div class="flex items-start justify-between mb-8">
        <div>
          <h1 class="text-2xl font-semibold text-gray-900">{{ enquiry.group_name }}</h1>
          <p class="text-sm text-gray-500 mt-1">
            <span v-if="enquiry.activity_name" class="font-medium text-gray-700">{{ enquiry.activity_name }} · </span>
            {{ enquiry.requested_date }}
            <span v-if="enquiry.preferred_time"> at {{ enquiry.preferred_time }}</span>
            <span v-if="enquiry.date_flexible" class="ml-1 text-xs text-amber-600">(flexible)</span>
            · {{ enquiry.participant_count }} participants
          </p>
        </div>
        <span :class="['text-sm font-medium px-3 py-1 rounded-full', statusColour[enquiry.status]]">
          {{ enquiry.status }}
        </span>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Left column -->
        <div class="lg:col-span-2 space-y-6">

          <!-- Contact -->
          <section class="bg-white border border-gray-200 rounded-lg p-5">
            <h2 class="text-sm font-semibold text-gray-900 mb-3">Contact</h2>
            <dl class="grid grid-cols-2 gap-2 text-sm">
              <dt class="text-gray-500">Name</dt><dd>{{ enquiry.contact_name }}</dd>
              <dt class="text-gray-500">Email</dt><dd>{{ enquiry.contact_email }}</dd>
              <dt class="text-gray-500">Phone</dt><dd>{{ enquiry.contact_phone || '—' }}</dd>
            </dl>
          </section>

          <!-- Activities -->
          <section class="bg-white border border-gray-200 rounded-lg p-5">
            <h2 class="text-sm font-semibold text-gray-900 mb-3">Activities</h2>

            <!-- Formal slots (admin-assigned with site/time) -->
            <ul v-if="enquiry.activities?.length" class="space-y-2">
              <li
                v-for="act in enquiry.activities"
                :key="act.id"
                class="text-sm border border-gray-100 rounded p-3"
              >
                <p class="font-medium text-gray-900">{{ act.activity_name }}</p>
                <p class="text-gray-500 text-xs mt-0.5">
                  {{ act.site_name }} · {{ act.start_time }} – {{ act.end_time }}
                  · {{ act.participant_count }} participants
                </p>
              </li>
            </ul>

            <!-- Requested activity from enquiry form, no formal slot yet -->
            <div v-else-if="enquiry.activity_name" class="text-sm border border-gray-100 rounded p-3">
              <p class="font-medium text-gray-900">{{ enquiry.activity_name }}</p>
              <p class="text-xs text-gray-400 mt-0.5">
                Requested · {{ enquiry.requested_date }}
                <span v-if="enquiry.preferred_time">at {{ enquiry.preferred_time }}</span>
                · {{ enquiry.participant_count }} participants
                <span v-if="enquiry.date_flexible"> · date/time flexible</span>
              </p>
            </div>

            <p v-else class="text-sm text-gray-400">No activity specified.</p>
          </section>

          <!-- Polls / responses -->
          <section v-if="enquiry.polls?.length" class="bg-white border border-gray-200 rounded-lg p-5">
            <div class="flex items-center justify-between mb-3">
              <h2 class="text-sm font-semibold text-gray-900">Instructor polls</h2>
              <span class="text-xs text-gray-500">
                {{ responseCount }} / {{ enquiry.polls.length }} responded · {{ availableCount }} available
              </span>
            </div>
            <table class="w-full text-sm">
              <thead>
                <tr class="text-left text-xs text-gray-400 border-b border-gray-100">
                  <th class="pb-2 font-normal">Instructor</th>
                  <th class="pb-2 font-normal">Channel</th>
                  <th class="pb-2 font-normal">Status</th>
                  <th class="pb-2 font-normal">Response</th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-50">
                <tr v-for="poll in enquiry.polls" :key="poll.id">
                  <td class="py-2 text-gray-900">{{ poll.instructor_name }}</td>
                  <td class="py-2 text-gray-500 capitalize">{{ poll.channel }}</td>
                  <td class="py-2">
                    <span :class="['font-medium capitalize', pollStatusColour[poll.status]]">
                      {{ poll.status }}
                    </span>
                  </td>
                  <td class="py-2 text-gray-600 capitalize">
                    {{ poll.response?.response || '—' }}
                  </td>
                </tr>
              </tbody>
            </table>
          </section>

          <!-- Notes -->
          <section v-if="enquiry.notes" class="bg-white border border-gray-200 rounded-lg p-5">
            <h2 class="text-sm font-semibold text-gray-900 mb-2">Notes</h2>
            <p class="text-sm text-gray-700 whitespace-pre-wrap">{{ enquiry.notes }}</p>
          </section>
        </div>

        <!-- Right column: actions -->
        <div class="space-y-3">
          <div class="bg-white border border-gray-200 rounded-lg p-5 space-y-3">
            <h2 class="text-sm font-semibold text-gray-900">Actions</h2>

            <button
              v-if="enquiry.status === 'new'"
              :disabled="actionLoading"
              class="w-full bg-blue-600 text-white text-sm font-medium py-2 rounded-md hover:bg-blue-700 transition-colors disabled:opacity-50"
              @click="canvass"
            >
              Start canvassing
            </button>

            <button
              v-if="enquiry.status === 'staffable'"
              :disabled="actionLoading"
              class="w-full bg-green-600 text-white text-sm font-medium py-2 rounded-md hover:bg-green-700 transition-colors disabled:opacity-50"
              @click="confirm"
            >
              Confirm booking
            </button>

            <button
              v-if="['new', 'canvassing', 'staffable'].includes(enquiry.status)"
              :disabled="actionLoading"
              class="w-full bg-white text-red-600 border border-red-200 text-sm font-medium py-2 rounded-md hover:bg-red-50 transition-colors disabled:opacity-50"
              @click="decline"
            >
              Decline enquiry
            </button>

            <p v-if="enquiry.status === 'canvassing'" class="text-xs text-gray-500">
              Polls have been sent. Waiting for responses before the enquiry can be confirmed.
            </p>
            <p v-if="enquiry.status === 'confirmed'" class="text-xs text-gray-500">
              This booking is confirmed.
            </p>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>
