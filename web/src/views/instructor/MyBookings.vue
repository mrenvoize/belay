<script setup>
import { ref, onMounted } from 'vue'
import client from '@/api/client.js'

const polls = ref([])
const bookings = ref([])
const loading = ref(true)
const updating = ref(null)
const updateError = ref('')

const responseLabels = {
  available: 'Available',
  maybe: 'Maybe',
  unavailable: 'Unavailable',
}

const responseColour = {
  available: 'bg-green-100 text-green-700',
  maybe: 'bg-yellow-100 text-yellow-700',
  unavailable: 'bg-red-100 text-red-700',
}

onMounted(async () => {
  try {
    const [pollsRes, bookingsRes] = await Promise.all([
      client.get('/instructor/polls'),
      client.get('/instructor/bookings'),
    ])
    polls.value = pollsRes.data
    bookings.value = bookingsRes.data
  } finally {
    loading.value = false
  }
})

async function updateResponse(poll, newResponse) {
  updating.value = poll.id
  updateError.value = ''
  try {
    await client.put(`/instructor/polls/${poll.id}`, {
      response: newResponse,
      willing_to_dual_supervise: poll.current_dual_supervise ?? false,
    })
    poll.current_response = newResponse
  } catch (err) {
    updateError.value = err?.response?.data?.error || 'Failed to update response.'
  } finally {
    updating.value = null
  }
}

function canUpgradeTo(poll, target) {
  const order = { unavailable: 0, maybe: 1, available: 2 }
  const current = poll.current_response
  if (!current) return true
  return order[target] > order[current]
}

function formatDate(dateStr) {
  return new Date(dateStr).toLocaleDateString('en-GB', {
    weekday: 'long', year: 'numeric', month: 'long', day: 'numeric',
  })
}

function formatTime(isoStr) {
  if (!isoStr) return null
  return new Date(isoStr).toLocaleTimeString('en-GB', { hour: '2-digit', minute: '2-digit' })
}
</script>

<template>
  <div class="space-y-10">
    <div v-if="loading" class="text-sm text-gray-400">Loading…</div>

    <template v-else>
      <!-- Active polls -->
      <section>
        <h2 class="text-lg font-semibold text-gray-900 mb-4">Active polls</h2>

        <div v-if="polls.length === 0" class="text-sm text-gray-500">
          No active polls at the moment.
        </div>

        <div v-else class="space-y-6">
          <p v-if="updateError" class="text-sm text-red-600">{{ updateError }}</p>

          <div
            v-for="poll in polls"
            :key="poll.id"
            class="bg-white border border-gray-200 rounded-lg p-5 space-y-4"
          >
            <div class="flex items-start justify-between gap-4">
              <div>
                <p class="font-medium text-gray-900">{{ poll.group_name }}</p>
                <p class="text-sm text-gray-500">
                  {{ poll.requested_date }}
                  <span v-if="poll.preferred_time"> at {{ poll.preferred_time }}</span>
                </p>
              </div>
              <div class="text-right text-xs text-gray-400 shrink-0">
                Expires {{ new Date(poll.expires_at).toLocaleDateString() }}
              </div>
            </div>

            <ul v-if="poll.slots.length" class="space-y-1">
              <li
                v-for="(slot, i) in poll.slots"
                :key="i"
                class="flex items-center gap-2 text-sm text-gray-700"
              >
                <span class="font-medium">{{ slot.activity_name }}</span>
                <span v-if="slot.start_time" class="text-xs text-gray-500">
                  {{ formatTime(slot.start_time) }}<template v-if="slot.end_time">–{{ formatTime(slot.end_time) }}</template>
                </span>
              </li>
            </ul>

            <div class="flex items-center gap-3">
              <span class="text-sm text-gray-600">Your response:</span>
              <span
                v-if="poll.current_response"
                :class="['text-xs font-medium px-2 py-0.5 rounded-full', responseColour[poll.current_response]]"
              >
                {{ responseLabels[poll.current_response] }}
              </span>
              <span v-else class="text-xs text-gray-400 italic">Not yet responded</span>
            </div>

            <div v-if="poll.current_response !== 'available'" class="flex gap-2">
              <button
                v-for="opt in ['available', 'maybe', 'unavailable']"
                :key="opt"
                :disabled="updating === poll.id || opt === poll.current_response || !canUpgradeTo(poll, opt)"
                class="text-xs font-medium px-3 py-1.5 rounded-md border transition-colors disabled:opacity-40 disabled:cursor-not-allowed"
                :class="opt === poll.current_response
                  ? 'bg-gray-900 text-white border-gray-900'
                  : 'bg-white text-gray-700 border-gray-300 hover:border-gray-600'"
                @click="updateResponse(poll, opt)"
              >
                {{ responseLabels[opt] }}
              </button>
            </div>
            <p v-else class="text-xs text-gray-400 italic">
              You've marked yourself as available. Contact an admin to change this.
            </p>

            <details class="text-sm">
              <summary class="cursor-pointer text-gray-500 hover:text-gray-700">
                Other respondents ({{ poll.respondents.length }})
              </summary>
              <ul class="mt-2 space-y-1 pl-2">
                <li
                  v-for="r in poll.respondents"
                  :key="r.instructor_name"
                  class="flex items-center gap-2 text-xs text-gray-600"
                >
                  <span>{{ r.instructor_name }}</span>
                  <span
                    v-if="r.response"
                    :class="['px-1.5 py-0.5 rounded-full', responseColour[r.response]]"
                  >{{ responseLabels[r.response] }}</span>
                  <span v-else class="text-gray-400 italic">{{ r.poll_status }}</span>
                </li>
              </ul>
            </details>
          </div>
        </div>
      </section>

      <!-- Confirmed bookings -->
      <section>
        <h2 class="text-lg font-semibold text-gray-900 mb-4">Confirmed bookings</h2>

        <div v-if="bookings.length === 0" class="text-sm text-gray-400">
          You have no confirmed bookings yet.
        </div>

        <div v-else class="space-y-4">
          <div
            v-for="booking in bookings"
            :key="booking.id"
            class="bg-white border border-gray-200 rounded-lg p-5 space-y-3"
          >
            <div class="flex items-start justify-between gap-4">
              <div>
                <p class="text-sm font-semibold text-gray-900">{{ booking.group_name }}</p>
                <p class="text-sm text-gray-500 mt-0.5">{{ formatDate(booking.requested_date) }}</p>
                <p class="text-xs text-gray-400 mt-0.5">{{ booking.participant_count }} participants</p>
              </div>
              <span class="text-xs bg-emerald-100 text-emerald-700 font-medium px-2 py-0.5 rounded-full shrink-0">
                Confirmed
              </span>
            </div>

            <ul v-if="booking.slots.length" class="space-y-1">
              <li
                v-for="(slot, i) in booking.slots"
                :key="i"
                class="flex items-center gap-2 text-sm text-gray-700"
              >
                <span class="font-medium">{{ slot.activity_name }}</span>
                <span v-if="slot.start_time" class="text-xs text-gray-500">
                  {{ formatTime(slot.start_time) }}<template v-if="slot.end_time">–{{ formatTime(slot.end_time) }}</template>
                </span>
                <span v-if="slot.role !== 'lead'" class="text-xs bg-gray-100 text-gray-600 px-1.5 py-0.5 rounded">{{ slot.role }}</span>
              </li>
            </ul>

            <div v-if="booking.other_instructors.length" class="text-xs text-gray-500">
              Also attending: {{ booking.other_instructors.join(', ') }}
            </div>
          </div>
        </div>
      </section>
    </template>
  </div>
</template>
