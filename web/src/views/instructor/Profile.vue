<script setup>
import { ref, reactive, onMounted } from 'vue'
import client from '@/api/client.js'

const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const error = ref('')

const icalUrl = ref('')

const form = reactive({
  notification_channel: 'email',
  telegram_chat_id: '',
  phone: '',
})

onMounted(async () => {
  try {
    const { data } = await client.get('/instructor/me')
    Object.assign(form, {
      notification_channel: data.notification_channel,
      telegram_chat_id: data.telegram_chat_id ?? '',
      phone: data.phone ?? '',
    })
    icalUrl.value = data.ical_url ?? ''
  } finally {
    loading.value = false
  }
})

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
  <div class="max-w-md">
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
        <p class="text-xs text-gray-400 mt-1">
          How you'll receive availability poll requests.
        </p>
      </div>

      <div v-if="form.notification_channel === 'telegram'">
        <label class="block text-sm font-medium text-gray-700 mb-1">Telegram chat ID</label>
        <input
          v-model="form.telegram_chat_id"
          type="text"
          class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
          placeholder="e.g. 123456789"
        />
        <p class="text-xs text-gray-400 mt-1">
          Start a chat with the Belay bot to receive your chat ID.
        </p>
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
  </div>
</template>
