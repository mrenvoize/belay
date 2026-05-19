<script setup>
import { ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import client from '@/api/client.js'
import { formatDate, formatTime } from '@/utils/date.js'

const route = useRoute()

const poll = ref(null)
const loading = ref(true)
const error = ref('')
const submitted = ref(false)
const submitting = ref(false)

const response = ref('')
const notes = ref('')
const willingToDualSupervise = ref(false)

const qualCapability = {
  supervising: 'Lead / Supervise',
  basic: 'Lead',
  training: 'Assistant',
}

onMounted(async () => {
  try {
    const { data } = await client.get(`/poll/${route.params.token}`)
    poll.value = data
  } catch (e) {
    error.value = e.response?.status === 404
      ? 'This link is invalid or has expired.'
      : 'Failed to load poll details. Please try again.'
  } finally {
    loading.value = false
  }
})

async function submit() {
  if (!response.value) return
  submitting.value = true
  try {
    await client.post(`/poll/${route.params.token}`, {
      response: response.value,
      notes: notes.value || undefined,
      willing_to_dual_supervise: poll.value?.ask_dual_supervise
        ? willingToDualSupervise.value
        : undefined,
    })
    submitted.value = true
  } catch {
    error.value = 'Failed to submit your response. Please try again.'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="max-w-lg">
    <div v-if="loading" class="text-sm text-gray-500">Loading…</div>

    <div v-else-if="error" class="bg-red-50 border border-red-200 rounded-lg p-5">
      <p class="text-sm text-red-800">{{ error }}</p>
    </div>

    <template v-else-if="poll">
      <div v-if="submitted" class="bg-green-50 border border-green-200 rounded-lg p-6">
        <h2 class="text-base font-semibold text-green-900">Response recorded</h2>
        <p class="mt-1 text-sm text-green-800">Thanks, {{ poll.instructor_name }}. Your response has been saved.</p>
      </div>

      <template v-else>
        <div class="mb-6">
          <h1 class="text-2xl font-semibold text-gray-900">Availability request</h1>
          <p class="mt-1 text-sm text-gray-500">Hi {{ poll.instructor_name }}, can you make this session?</p>
        </div>

        <!-- Enquiry summary -->
        <div class="bg-white border border-gray-200 rounded-lg p-5 mb-6 space-y-3">
          <div class="grid grid-cols-2 gap-2 text-sm">
            <dt class="text-gray-500">Date</dt>
            <dd class="text-gray-900 font-medium">{{ formatDate(poll.enquiry?.requested_date) }}</dd>
            <dt class="text-gray-500">Group</dt>
            <dd class="text-gray-900">{{ poll.enquiry?.group_name }}</dd>
            <dt class="text-gray-500">Participants</dt>
            <dd class="text-gray-900">{{ poll.enquiry?.participant_count }}</dd>
          </div>

          <div v-if="poll.activities?.length" class="pt-2 border-t border-gray-100">
            <p class="text-xs text-gray-500 font-medium uppercase tracking-wide mb-2">Activities</p>
            <ul class="space-y-1">
              <li
                v-for="act in poll.activities"
                :key="act.id"
                class="text-sm text-gray-900"
              >
                <span class="font-medium">{{ act.activity_name }}</span>
                <span v-if="act.qualification_level" class="ml-2 text-xs font-medium px-1.5 py-0.5 rounded bg-blue-100 text-blue-700">{{ qualCapability[act.qualification_level] ?? act.qualification_level }}</span>
                <span v-if="act.site_name" class="text-gray-500"> · {{ act.site_name }}</span>
                <span v-if="act.start_time" class="text-gray-500"> · {{ formatTime(act.start_time) }} – {{ formatTime(act.end_time) }}</span>
              </li>
            </ul>
          </div>
        </div>

        <!-- Response buttons -->
        <div class="mb-5">
          <p class="text-sm font-medium text-gray-700 mb-3">Are you available?</p>
          <div class="flex gap-3">
            <button
              v-for="opt in [{ value: 'available', label: 'Available' }, { value: 'maybe', label: 'Maybe' }, { value: 'unavailable', label: 'Unavailable' }]"
              :key="opt.value"
              type="button"
              :class="[
                'flex-1 py-2.5 text-sm font-medium rounded-md border transition-colors',
                response === opt.value
                  ? 'bg-gray-900 text-white border-gray-900'
                  : 'bg-white text-gray-700 border-gray-300 hover:border-gray-900',
              ]"
              @click="response = opt.value"
            >
              {{ opt.label }}
            </button>
          </div>
        </div>

        <!-- Dual supervise question -->
        <div v-if="poll.ask_dual_supervise" class="mb-5 p-4 bg-blue-50 border border-blue-200 rounded-lg">
          <p class="text-sm font-medium text-blue-900 mb-1">Dual supervision</p>
          <p class="text-sm text-blue-800 mb-3">
            These activities run simultaneously. As a supervising instructor for both,
            would you be willing to supervise both at once?
          </p>
          <label class="flex items-center gap-2 text-sm text-blue-900">
            <input v-model="willingToDualSupervise" type="checkbox" class="rounded" />
            Yes, I'm willing to dual-supervise
          </label>
        </div>

        <!-- Notes -->
        <div class="mb-6">
          <label for="notes" class="block text-sm font-medium text-gray-700 mb-1">
            Notes <span class="text-gray-400">(optional)</span>
          </label>
          <textarea
            id="notes"
            v-model="notes"
            rows="3"
            placeholder="Anything the coordinator should know"
            class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900 resize-none"
          />
        </div>

        <button
          type="button"
          :disabled="!response || submitting"
          class="w-full bg-gray-900 text-white text-sm font-medium py-2.5 rounded-md hover:bg-gray-800 transition-colors disabled:opacity-40"
          @click="submit"
        >
          {{ submitting ? 'Submitting…' : 'Submit response' }}
        </button>
      </template>
    </template>
  </div>
</template>
