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

const qualifications = ref([])
const activities = ref([])
const qualSaving = ref(false)
const qualError = ref('')
const newQual = reactive({ activity_id: '', level: 'supervising', qualified_at: '', expires_at: '' })

const availableActivities = computed(() =>
  activities.value.filter(a => !qualifications.value.some(q => q.activity_id === a.id))
)

onMounted(async () => {
  if (!isEdit.value) return
  loading.value = true
  try {
    const [detailRes, activitiesRes] = await Promise.all([
      client.get(`/admin/instructors/${route.params.id}`),
      client.get('/admin/activities'),
    ])
    const data = detailRes.data
    Object.assign(form, {
      name: data.name,
      email: data.email,
      phone: data.phone ?? '',
      telegram_chat_id: data.telegram_chat_id ?? '',
      notification_channel: data.notification_channel,
    })
    qualifications.value = data.qualifications ?? []
    activities.value = activitiesRes.data ?? []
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

async function addQualification() {
  if (!newQual.activity_id || !newQual.qualified_at) return
  qualError.value = ''
  qualSaving.value = true
  try {
    await client.put(
      `/admin/instructors/${route.params.id}/qualifications/${newQual.activity_id}`,
      {
        level: newQual.level,
        qualified_at: newQual.qualified_at,
        expires_at: newQual.expires_at || undefined,
      }
    )
    const { data } = await client.get(`/admin/instructors/${route.params.id}`)
    qualifications.value = data.qualifications ?? []
    Object.assign(newQual, { activity_id: '', level: 'supervising', qualified_at: '', expires_at: '' })
  } catch (e) {
    qualError.value = e.response?.data?.error ?? 'Failed to save qualification.'
  } finally {
    qualSaving.value = false
  }
}

async function removeQualification(activityId) {
  await client.delete(`/admin/instructors/${route.params.id}/qualifications/${activityId}`)
  qualifications.value = qualifications.value.filter(q => q.activity_id !== activityId)
}

function levelLabel(level) {
  return { supervising: 'Supervising', basic: 'Basic', training: 'Training' }[level] ?? level
}
</script>

<template>
  <div class="max-w-xl">
    <h1 class="text-2xl font-semibold text-gray-900 mb-8">
      {{ isEdit ? 'Edit instructor' : 'Add instructor' }}
    </h1>

    <div v-if="loading" class="text-sm text-gray-400">Loading…</div>

    <template v-else>
      <!-- Main form -->
      <form class="space-y-5" @submit.prevent="submit">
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

      <!-- Qualifications (edit mode only) -->
      <section v-if="isEdit" class="mt-10 pt-8 border-t border-gray-200">
        <h2 class="text-base font-semibold text-gray-900 mb-4">Qualifications</h2>

        <!-- Existing qualifications -->
        <div v-if="qualifications.length" class="mb-5 space-y-2">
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
              <span class="ml-2 text-gray-500">from {{ q.qualified_at }}</span>
              <span v-if="q.expires_at" class="text-gray-400"> · expires {{ q.expires_at }}</span>
            </div>
            <button
              class="text-xs text-red-500 hover:text-red-700 ml-4 shrink-0"
              @click="removeQualification(q.activity_id)"
            >
              Remove
            </button>
          </div>
        </div>
        <p v-else class="text-sm text-gray-400 mb-5">No qualifications recorded yet.</p>

        <!-- Add qualification form -->
        <div v-if="availableActivities.length" class="bg-gray-50 border border-gray-200 rounded-lg p-4 space-y-3">
          <p class="text-xs font-semibold text-gray-600 uppercase tracking-wide">Add qualification</p>

          <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label class="block text-xs font-medium text-gray-600 mb-1">Activity</label>
              <select
                v-model="newQual.activity_id"
                class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
              >
                <option value="">Select activity…</option>
                <option v-for="a in availableActivities" :key="a.id" :value="a.id">{{ a.name }}</option>
              </select>
            </div>

            <div>
              <label class="block text-xs font-medium text-gray-600 mb-1">Level</label>
              <select
                v-model="newQual.level"
                class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
              >
                <option value="supervising">Supervising</option>
                <option value="basic">Basic</option>
                <option value="training">Training</option>
              </select>
            </div>

            <div>
              <label class="block text-xs font-medium text-gray-600 mb-1">Qualified from</label>
              <input
                v-model="newQual.qualified_at"
                type="date"
                class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
              />
            </div>

            <div>
              <label class="block text-xs font-medium text-gray-600 mb-1">
                Expires <span class="text-gray-400">(optional)</span>
              </label>
              <input
                v-model="newQual.expires_at"
                type="date"
                class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
              />
            </div>
          </div>

          <p v-if="qualError" class="text-xs text-red-600">{{ qualError }}</p>

          <button
            :disabled="!newQual.activity_id || !newQual.qualified_at || qualSaving"
            class="bg-gray-900 text-white text-sm font-medium px-4 py-1.5 rounded hover:bg-gray-800 transition-colors disabled:opacity-50"
            @click="addQualification"
          >
            {{ qualSaving ? 'Saving…' : 'Add qualification' }}
          </button>
        </div>
        <p v-else-if="activities.length && !availableActivities.length" class="text-sm text-gray-400">
          All activities are already qualified.
        </p>
      </section>
    </template>
  </div>
</template>
