<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import client from '@/api/client.js'

const route = useRoute()
const router = useRouter()

const isEdit = computed(() => !!route.params.id)
const loading = ref(false)
const saving = ref(false)
const error = ref('')

const form = reactive({
  name: '',
  email: '',
  phone: '',
  telegram_chat_id: '',
  notification_channel: 'email',
})

onMounted(async () => {
  if (!isEdit.value) return
  loading.value = true
  try {
    const { data } = await client.get(`/admin/instructors/${route.params.id}`)
    Object.assign(form, {
      name: data.name,
      email: data.email,
      phone: data.phone ?? '',
      telegram_chat_id: data.telegram_chat_id ?? '',
      notification_channel: data.notification_channel,
    })
  } finally {
    loading.value = false
  }
})

async function submit() {
  error.value = ''
  saving.value = true
  try {
    if (isEdit.value) {
      await client.put(`/admin/instructors/${route.params.id}`, form)
    } else {
      await client.post('/admin/instructors', form)
    }
    router.push({ name: 'admin-instructors' })
  } catch (e) {
    error.value = e.response?.data?.error ?? 'Failed to save instructor.'
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="max-w-xl">
    <h1 class="text-2xl font-semibold text-gray-900 mb-8">
      {{ isEdit ? 'Edit instructor' : 'Add instructor' }}
    </h1>

    <div v-if="loading" class="text-sm text-gray-400">Loading…</div>

    <form v-else class="space-y-5" @submit.prevent="submit">
      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Name</label>
        <input
          v-model="form.name"
          type="text"
          required
          class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
        />
      </div>

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Email</label>
        <input
          v-model="form.email"
          type="email"
          required
          class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
        />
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

      <div>
        <label class="block text-sm font-medium text-gray-700 mb-1">Preferred notification channel</label>
        <select
          v-model="form.notification_channel"
          class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
        >
          <option value="email">Email</option>
          <option value="telegram">Telegram</option>
        </select>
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
          The instructor must start a conversation with the bot first.
          Their chat ID is returned by the /start command.
        </p>
      </div>

      <p v-if="error" class="text-sm text-red-600">{{ error }}</p>

      <div class="flex gap-3 pt-2">
        <button
          type="submit"
          :disabled="saving"
          class="bg-gray-900 text-white text-sm font-medium px-5 py-2 rounded-md hover:bg-gray-800 transition-colors disabled:opacity-50"
        >
          {{ saving ? 'Saving…' : (isEdit ? 'Save changes' : 'Add instructor') }}
        </button>
        <RouterLink
          :to="{ name: 'admin-instructors' }"
          class="text-sm text-gray-500 hover:text-gray-900 py-2"
        >
          Cancel
        </RouterLink>
      </div>
    </form>
  </div>
</template>
