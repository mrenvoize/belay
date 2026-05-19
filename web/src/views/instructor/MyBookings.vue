<script setup>
import { ref, computed, onMounted } from 'vue'
import client from '@/api/client.js'

const polls = ref([])
const bookings = ref([])
const loading = ref(true)
const updating = ref(null)
const updateError = ref('')

// --- Week calendar ---
const weekStart = ref(null)  // Date — Monday of displayed week
const selectedDay = ref(null) // Date — currently highlighted day

function parseDateStr(str) {
  // Parse "YYYY-MM-DD" as local date (avoids UTC-midnight timezone shift)
  if (!str) return null
  const [y, m, d] = str.split('-').map(Number)
  return new Date(y, m - 1, d)
}

function toMonday(date) {
  const d = new Date(date)
  d.setHours(0, 0, 0, 0)
  const day = d.getDay() // 0=Sun
  d.setDate(d.getDate() - (day === 0 ? 6 : day - 1))
  return d
}

function addDays(date, n) {
  const d = new Date(date)
  d.setDate(d.getDate() + n)
  return d
}

function sameDay(a, b) {
  return a && b &&
    a.getFullYear() === b.getFullYear() &&
    a.getMonth() === b.getMonth() &&
    a.getDate() === b.getDate()
}

function dateKey(date) {
  return `${date.getFullYear()}-${String(date.getMonth() + 1).padStart(2, '0')}-${String(date.getDate()).padStart(2, '0')}`
}

const weekDays = computed(() => {
  if (!weekStart.value) return []
  return [0, 1, 2, 3, 4, 5, 6].map(n => addDays(weekStart.value, n))
})

const weekLabel = computed(() => {
  if (!weekDays.value.length) return ''
  const start = weekDays.value[0]
  const end = weekDays.value[6]
  const monthFmt = new Intl.DateTimeFormat('en-GB', { month: 'long', year: 'numeric' })
  if (start.getMonth() === end.getMonth()) return monthFmt.format(start)
  return `${new Intl.DateTimeFormat('en-GB', { month: 'short' }).format(start)} – ${monthFmt.format(end)}`
})

const itemDateMap = computed(() => {
  const map = new Map()
  for (const poll of polls.value) {
    if (!poll.requested_date) continue
    const key = poll.requested_date.substring(0, 10)
    if (!map.has(key)) map.set(key, { polls: [], bookings: [] })
    map.get(key).polls.push(poll)
  }
  for (const booking of bookings.value) {
    if (!booking.requested_date) continue
    const key = booking.requested_date.substring(0, 10)
    if (!map.has(key)) map.set(key, { polls: [], bookings: [] })
    map.get(key).bookings.push(booking)
  }
  return map
})

function dayItems(date) {
  return itemDateMap.value.get(dateKey(date)) ?? { polls: [], bookings: [] }
}

function prevWeek() { weekStart.value = addDays(weekStart.value, -7) }
function nextWeek() { weekStart.value = addDays(weekStart.value, 7) }

function jumpToWeekOf(dateStr) {
  const d = parseDateStr(dateStr)
  if (!d) return
  weekStart.value = toMonday(d)
  selectedDay.value = d
}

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

const qualCapability = {
  supervising: 'Lead / Supervise',
  basic: 'Lead',
  training: 'Assistant',
}

const roleLabel = {
  lead: 'Lead',
  assistant: 'Assistant',
  dual_supervisor: 'Dual Supervisor',
}

onMounted(async () => {
  weekStart.value = toMonday(new Date())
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

    <!-- Week calendar strip -->
    <section v-if="weekStart" class="bg-white border border-gray-200 rounded-lg p-4">
      <div class="flex items-center justify-between mb-3">
        <button
          class="p-1 rounded hover:bg-gray-100 text-gray-500 hover:text-gray-800 transition-colors"
          aria-label="Previous week"
          @click="prevWeek"
        >
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M15 19l-7-7 7-7" />
          </svg>
        </button>
        <span class="text-sm font-medium text-gray-700">{{ weekLabel }}</span>
        <button
          class="p-1 rounded hover:bg-gray-100 text-gray-500 hover:text-gray-800 transition-colors"
          aria-label="Next week"
          @click="nextWeek"
        >
          <svg class="w-5 h-5" fill="none" viewBox="0 0 24 24" stroke="currentColor" stroke-width="2">
            <path stroke-linecap="round" stroke-linejoin="round" d="M9 5l7 7-7 7" />
          </svg>
        </button>
      </div>

      <div class="grid grid-cols-7 gap-1">
        <button
          v-for="day in weekDays"
          :key="dateKey(day)"
          class="flex flex-col items-center py-2 px-1 rounded-lg transition-colors"
          :class="[
            sameDay(day, selectedDay)
              ? 'bg-slate-800 text-white'
              : sameDay(day, new Date())
                ? 'bg-blue-50 text-blue-700 ring-1 ring-blue-200'
                : 'hover:bg-gray-50 text-gray-700',
          ]"
          @click="selectedDay = sameDay(day, selectedDay) ? null : new Date(day)"
        >
          <span class="text-xs font-medium uppercase tracking-wide"
            :class="sameDay(day, selectedDay) ? 'text-slate-300' : 'text-gray-400'"
          >
            {{ day.toLocaleDateString('en-GB', { weekday: 'short' }) }}
          </span>
          <span class="text-sm font-semibold mt-0.5">{{ day.getDate() }}</span>
          <div class="flex gap-0.5 mt-1 min-h-[6px]">
            <span
              v-if="dayItems(day).polls.length"
              class="w-1.5 h-1.5 rounded-full"
              :class="sameDay(day, selectedDay) ? 'bg-orange-300' : 'bg-orange-400'"
              :title="`${dayItems(day).polls.length} poll(s)`"
            />
            <span
              v-if="dayItems(day).bookings.length"
              class="w-1.5 h-1.5 rounded-full"
              :class="sameDay(day, selectedDay) ? 'bg-emerald-300' : 'bg-emerald-500'"
              :title="`${dayItems(day).bookings.length} booking(s)`"
            />
          </div>
        </button>
      </div>

      <div class="mt-3 flex items-center gap-4 text-xs text-gray-400">
        <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-full bg-orange-400 inline-block" /> Poll</span>
        <span class="flex items-center gap-1"><span class="w-2 h-2 rounded-full bg-emerald-500 inline-block" /> Booking</span>
      </div>
    </section>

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
            class="bg-white border border-gray-200 rounded-lg p-5 space-y-4 cursor-pointer hover:border-gray-300 transition-colors"
            :class="selectedDay && sameDay(selectedDay, parseDateStr(poll.requested_date)) ? 'ring-2 ring-slate-300' : ''"
            @click="jumpToWeekOf(poll.requested_date)"
          >
            <div class="flex items-start justify-between gap-4">
              <div>
                <p class="font-medium text-gray-900">{{ poll.group_name }}</p>
                <p class="text-sm text-gray-500">
                  {{ poll.requested_date }}
                  <span v-if="poll.preferred_time"> at {{ poll.preferred_time }}</span>
                </p>
                <p class="text-xs text-gray-400 mt-0.5">{{ poll.participant_count }} participants</p>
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
                <span
                  v-if="slot.qualification_level"
                  class="text-xs font-medium px-1.5 py-0.5 rounded bg-blue-100 text-blue-700"
                >{{ qualCapability[slot.qualification_level] ?? slot.qualification_level }}</span>
                <span v-if="slot.site_name" class="text-xs text-gray-500">· {{ slot.site_name }}</span>
                <span v-if="slot.start_time" class="text-xs text-gray-500">
                  · {{ formatTime(slot.start_time) }}<template v-if="slot.end_time">–{{ formatTime(slot.end_time) }}</template>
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
                @click.stop="updateResponse(poll, opt)"
              >
                {{ responseLabels[opt] }}
              </button>
            </div>
            <p v-else class="text-xs text-gray-400 italic">
              You've marked yourself as available. Contact an admin to change this.
            </p>

            <details class="text-sm" @click.stop>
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
            class="bg-white border border-gray-200 rounded-lg p-5 space-y-3 cursor-pointer hover:border-gray-300 transition-colors"
            :class="selectedDay && sameDay(selectedDay, parseDateStr(booking.requested_date)) ? 'ring-2 ring-slate-300' : ''"
            @click="jumpToWeekOf(booking.requested_date)"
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
                <span class="text-xs bg-gray-100 text-gray-600 px-1.5 py-0.5 rounded">{{ roleLabel[slot.role] ?? slot.role }}</span>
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
