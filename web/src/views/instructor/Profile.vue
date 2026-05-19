<script setup>
import { ref, reactive, computed, onMounted, onUnmounted } from 'vue'
import QRCode from 'qrcode'
import client from '@/api/client.js'
import { formatDate } from '@/utils/date.js'

const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')
const icalUrl = ref('')

const qualifications = ref([])
const activities = ref([])

const qualifiedActivityIds = computed(() => new Set(qualifications.value.map(q => q.activity_id)))
const unqualifiedActivities = computed(() => activities.value.filter(a => !qualifiedActivityIds.value.has(a.id)))

function expiryStatus(q) {
  if (!q.expires_at) return 'none'
  const expires = new Date(q.expires_at)
  const daysLeft = Math.floor((expires - new Date()) / (1000 * 60 * 60 * 24))
  if (daysLeft < 0) return 'expired'
  if (daysLeft < 90) return 'expiring'
  return 'valid'
}
function expiryBadgeClass(q) {
  const s = expiryStatus(q)
  if (s === 'expired') return 'bg-red-100 text-red-700'
  if (s === 'expiring') return 'bg-amber-100 text-amber-700'
  return 'bg-green-100 text-green-700'
}
function expiryLabel(q) {
  if (!q.expires_at) return null
  const s = expiryStatus(q)
  const d = formatDate(q.expires_at)
  if (s === 'expired') return `Expired ${d}`
  if (s === 'expiring') return `Expires ${d}`
  return `Valid until ${d}`
}
function levelLabel(level) {
  return { supervising: 'Supervising', basic: 'Basic', training: 'Training' }[level] ?? level
}

const form = reactive({
  notification_channel: 'email',
  phone: '',
})

const telegramVerified = ref(false)
const connectingTelegram = ref(false)
const telegramLink = ref('')
const qrDataUrl = ref('')
const connectError = ref('')

let pollInterval = null
let connectTimeout = null

onMounted(async () => {
  try {
    const [meRes, qualsRes, activitiesRes] = await Promise.all([
      client.get('/instructor/me'),
      client.get('/instructor/qualifications'),
      client.get('/instructor/activities'),
    ])
    Object.assign(form, {
      notification_channel: meRes.data.notification_channel,
      phone: meRes.data.phone ?? '',
    })
    telegramVerified.value = !!(meRes.data.telegram_chat_id)
    icalUrl.value = meRes.data.ical_url ?? ''
    qualifications.value = qualsRes.data ?? []
    activities.value = activitiesRes.data ?? []
  } finally {
    loading.value = false
  }
})

onUnmounted(() => {
  stopPolling()
})

function stopPolling() {
  if (pollInterval) {
    clearInterval(pollInterval)
    pollInterval = null
  }
  if (connectTimeout) {
    clearTimeout(connectTimeout)
    connectTimeout = null
  }
}

async function connectTelegram() {
  connectError.value = ''
  connectingTelegram.value = true
  telegramVerified.value = false
  telegramLink.value = ''
  qrDataUrl.value = ''
  stopPolling()

  try {
    const { data } = await client.post('/instructor/me/telegram/connect')
    telegramLink.value = data.link
    qrDataUrl.value = await QRCode.toDataURL(data.link, { width: 200, margin: 2 })

    pollInterval = setInterval(async () => {
      try {
        const { data: status } = await client.get('/instructor/me/telegram/status')
        if (status.verified) {
          telegramVerified.value = true
          connectingTelegram.value = false
          telegramLink.value = ''
          qrDataUrl.value = ''
          stopPolling()
        }
      } catch {
        // keep polling on transient errors
      }
    }, 2000)

    // Match the 15-minute token lifetime
    connectTimeout = setTimeout(() => {
      if (connectingTelegram.value) {
        connectingTelegram.value = false
        connectError.value = 'Connection timed out. Please try again.'
        stopPolling()
      }
    }, 15 * 60 * 1000)
  } catch {
    connectingTelegram.value = false
    connectError.value = 'Failed to start Telegram connection. Please try again.'
  }
}

async function submit() {
  error.value = ''
  saving.value = true
  saved.value = false
  try {
    await client.put('/instructor/me', form)
    saved.value = true
    setTimeout(() => { saved.value = false }, 3000)
  } catch {
    error.value = 'Failed to save preferences.'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="w-full max-w-md">
    <h1 class="text-2xl font-semibold text-gray-900 mb-8">My profile</h1>

    <div v-if="loading" class="text-sm text-gray-400">Loading…</div>

    <form v-else class="space-y-5" @submit.prevent="submit">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Preferred notification channel</label>
        <select
          v-model="form.notification_channel"
          class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
        >
          <option value="email">Email</option>
          <option value="telegram">Telegram</option>
        </select>
        <p class="text-xs text-gray-400 mt-1">How you'll receive availability poll requests.</p>
      </div>

      <!-- Telegram connection panel -->
      <div v-if="form.notification_channel === 'telegram'" class="border border-gray-200 rounded-lg p-4 space-y-3">

        <!-- Already connected -->
        <template v-if="telegramVerified && !connectingTelegram">
          <div class="flex items-center gap-2 text-sm text-green-700">
            <svg class="w-4 h-4 shrink-0" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M5 13l4 4L19 7" />
            </svg>
            Telegram connected
          </div>
          <button
            type="button"
            class="text-xs text-gray-500 underline hover:text-gray-700"
            @click="connectTelegram"
          >
            Reconnect
          </button>
        </template>

        <!-- QR code shown while waiting for bot confirmation -->
        <template v-else-if="connectingTelegram">
          <p class="text-sm font-medium text-gray-700">Scan the QR code or tap the link:</p>
          <div class="flex justify-center">
            <img v-if="qrDataUrl" :src="qrDataUrl" alt="Telegram connect QR code" class="rounded" />
          </div>
          <a
            :href="telegramLink"
            target="_blank"
            rel="noopener"
            class="block text-center text-sm text-blue-600 hover:underline break-all"
          >{{ telegramLink }}</a>
          <p class="text-xs text-gray-500">
            Open Telegram and press <strong>Start</strong>. This page will update automatically.
          </p>
          <div class="flex items-center gap-2 text-xs text-gray-400">
            <svg class="w-3 h-3 animate-spin shrink-0" fill="none" viewBox="0 0 24 24">
              <circle class="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" stroke-width="4" />
              <path class="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8v8z" />
            </svg>
            Waiting for confirmation…
          </div>
          <p v-if="connectError" class="text-xs text-red-600">{{ connectError }}</p>
        </template>

        <!-- Not yet connected -->
        <template v-else>
          <p class="text-sm text-gray-600">Connect your Telegram account to receive notifications via the Belay bot.</p>
          <button
            type="button"
            class="bg-[#229ED9] text-white text-sm font-medium px-4 py-2 rounded-md hover:bg-[#1d8bbf] transition-colors"
            @click="connectTelegram"
          >
            Connect Telegram
          </button>
          <p v-if="connectError" class="text-xs text-red-600">{{ connectError }}</p>
        </template>

      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">
          Phone <span class="text-gray-400">(optional)</span>
        </label>
        <input
          v-model="form.phone"
          type="tel"
          class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
        />
      </div>

      <p v-if="error" class="text-sm text-red-600">{{ error }}</p>

      <div class="flex items-center gap-4">
        <button
          type="submit"
          :disabled="saving"
          class="bg-gray-900 text-white text-sm font-medium px-5 py-2 rounded-md hover:bg-gray-800 transition-colors disabled:opacity-50"
        >
          {{ saving ? 'Saving…' : 'Save preferences' }}
        </button>
        <span v-if="saved" class="text-sm text-green-600">Saved</span>
      </div>
    </form>

    <!-- iCal feed -->
    <div v-if="icalUrl" class="mt-10 pt-8 border-t border-gray-200">
      <h2 class="text-sm font-semibold text-gray-900 mb-2">Calendar feed</h2>
      <p class="text-sm text-gray-500 mb-3">
        Subscribe to your confirmed bookings in any calendar app (Google Calendar, Apple Calendar, Outlook, etc.).
      </p>
      <div class="flex items-center gap-2">
        <input
          :value="icalUrl"
          readonly
          class="flex-1 px-3 py-2 border border-gray-200 rounded-md text-xs text-gray-600 bg-gray-50 font-mono"
        />
        <button
          type="button"
          class="shrink-0 text-xs text-gray-600 border border-gray-300 px-3 py-2 rounded-md hover:bg-gray-50 transition-colors"
          @click="navigator.clipboard.writeText(icalUrl)"
        >
          Copy
        </button>
      </div>
    </div>

    <!-- Qualifications -->
    <div class="mt-10 pt-8 border-t border-gray-200">
      <h2 class="text-sm font-semibold text-gray-900 mb-4">My qualifications</h2>

      <div v-if="qualifications.length" class="space-y-2 mb-6">
        <div
          v-for="q in qualifications"
          :key="q.activity_id"
          class="flex items-center justify-between bg-white border border-gray-200 rounded-lg px-4 py-3 text-sm"
        >
          <div>
            <span class="font-medium text-gray-900">{{ q.activity_name }}</span>
            <span class="ml-2 text-xs font-medium px-1.5 py-0.5 rounded bg-gray-100 text-gray-600">
              {{ levelLabel(q.level) }}
            </span>
            <span class="ml-2 text-gray-500">from {{ formatDate(q.qualified_at) }}</span>
          </div>
          <div v-if="q.expires_at" :class="['text-xs font-medium px-2 py-0.5 rounded', expiryBadgeClass(q)]">
            {{ expiryLabel(q) }}
          </div>
          <div v-else class="text-xs text-gray-400">No expiry</div>
        </div>
      </div>
      <p v-else class="text-sm text-gray-400 mb-6">No qualifications recorded yet. Contact an admin to update your record.</p>

      <div v-if="unqualifiedActivities.length" class="pt-4 border-t border-gray-100">
        <p class="text-xs font-medium text-gray-500 uppercase tracking-wide mb-2">Other activities available</p>
        <p class="text-sm text-gray-500 mb-3">Speak to an admin if you'd like to train for any of these.</p>
        <div class="space-y-1">
          <div
            v-for="a in unqualifiedActivities"
            :key="a.id"
            class="text-sm text-gray-700 px-2"
          >
            {{ a.name }}<span v-if="a.description" class="text-gray-400 ml-1">— {{ a.description }}</span>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>
