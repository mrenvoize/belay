<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import client from '@/api/client.js'
import { formatDate } from '@/utils/date.js'

const route = useRoute()
const router = useRouter()

const isEdit = computed(() => !!route.params.id)
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const warning = ref('')

const form = reactive({
  name: '',
  email: '',
  phone: '',
  telegram_chat_id: '',
  notification_channel: 'email',
})

const qualifications = ref([])
const activities = ref([])
const sites = ref([])
const instructorActivitySites = ref([])
const qualSaving = ref(false)
const qualError = ref('')
const newQual = reactive({ activity_id: '', level: 'supervising', qualified_at: '', expires_at: '' })
const editingQual = ref(null)
const editForm = reactive({ level: '', qualified_at: '', expires_at: '' })
const renewingQual = ref(null)
const renewExpiresAt = ref('')

const availableActivities = computed(() =>
  activities.value.filter(a => !qualifications.value.some(q => q.activity_id === a.id))
)

function instructorSitesForActivity(activityID) {
  return instructorActivitySites.value
    .filter(ias => ias.activity_id === activityID)
    .map(ias => ias.site_id)
}

onMounted(async () => {
  if (!isEdit.value) return
  loading.value = true
  try {
    const [detailRes, activitiesRes, sitesRes] = await Promise.all([
      client.get(`/admin/instructors/${route.params.id}`),
      client.get('/admin/activities'),
      client.get('/admin/sites'),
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
    instructorActivitySites.value = data.activity_sites ?? []
    activities.value = activitiesRes.data ?? []
    sites.value = sitesRes.data ?? []
  } finally {
    loading.value = false
  }
})

async function reloadInstructor() {
  const { data } = await client.get(`/admin/instructors/${route.params.id}`)
  qualifications.value = data.qualifications ?? []
  instructorActivitySites.value = data.activity_sites ?? []
}

async function submit() {
  error.value = ''
  warning.value = ''
  saving.value = true
  try {
    if (isEdit.value) {
      await client.put(`/admin/instructors/${route.params.id}`, form)
      router.push({ name: 'admin-instructors' })
    } else {
      const { data } = await client.post('/admin/instructors', form)
      if (data?.warning) {
        warning.value = data.warning
      } else {
        router.push({ name: 'admin-instructors' })
      }
    }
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
    await reloadInstructor()
    Object.assign(newQual, { activity_id: '', level: 'supervising', qualified_at: '', expires_at: '' })
  } catch (e) {
    qualError.value = e.response?.data?.error ?? 'Failed to save qualification.'
  } finally {
    qualSaving.value = false
  }
}

async function removeQualification(activityId) {
  await client.delete(`/admin/instructors/${route.params.id}/qualifications/${activityId}`)
  await reloadInstructor()
}

function startEdit(q) {
  editingQual.value = q.activity_id
  renewingQual.value = null
  Object.assign(editForm, { level: q.level, qualified_at: q.qualified_at, expires_at: q.expires_at ?? '' })
}

function cancelEdit() {
  editingQual.value = null
}

async function saveEdit(activityId) {
  qualError.value = ''
  qualSaving.value = true
  try {
    await client.put(
      `/admin/instructors/${route.params.id}/qualifications/${activityId}`,
      { level: editForm.level, qualified_at: editForm.qualified_at, expires_at: editForm.expires_at || undefined }
    )
    await reloadInstructor()
    editingQual.value = null
  } catch (e) {
    qualError.value = e.response?.data?.error ?? 'Failed to save qualification.'
  } finally {
    qualSaving.value = false
  }
}

function startRenew(q) {
  renewingQual.value = q.activity_id
  editingQual.value = null
  const next = new Date()
  next.setFullYear(next.getFullYear() + 1)
  renewExpiresAt.value = next.toISOString().slice(0, 10)
}

function cancelRenew() {
  renewingQual.value = null
}

async function saveRenew(q) {
  qualError.value = ''
  qualSaving.value = true
  try {
    await client.put(
      `/admin/instructors/${route.params.id}/qualifications/${q.activity_id}`,
      { level: q.level, qualified_at: q.qualified_at, expires_at: renewExpiresAt.value }
    )
    await reloadInstructor()
    renewingQual.value = null
  } catch (e) {
    qualError.value = e.response?.data?.error ?? 'Failed to renew qualification.'
  } finally {
    qualSaving.value = false
  }
}

async function toggleActivitySite(activityID, siteID, linked) {
  if (linked) {
    await client.delete(`/admin/instructors/${route.params.id}/qualifications/${activityID}/sites/${siteID}`)
  } else {
    await client.post(`/admin/instructors/${route.params.id}/qualifications/${activityID}/sites/${siteID}`)
  }
  await reloadInstructor()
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

        <p v-if="warning" class="text-sm text-amber-700 bg-amber-50 border border-amber-200 rounded-md px-3 py-2">{{ warning }}</p>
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
            class="bg-white border border-gray-200 rounded-lg text-sm"
          >
            <!-- View row -->
            <div v-if="editingQual !== q.activity_id && renewingQual !== q.activity_id">
              <div class="flex items-center justify-between px-4 py-3">
                <div>
                  <span class="font-medium text-gray-900">{{ q.activity_name }}</span>
                  <span class="ml-2 text-xs font-medium px-1.5 py-0.5 rounded bg-gray-100 text-gray-600">
                    {{ levelLabel(q.level) }}
                  </span>
                  <span class="ml-2 text-gray-500">from {{ formatDate(q.qualified_at) }}</span>
                  <span v-if="q.expires_at" class="text-gray-400"> · expires {{ formatDate(q.expires_at) }}</span>
                </div>
                <div class="flex items-center gap-3 ml-4 shrink-0">
                  <button class="text-xs text-blue-600 hover:text-blue-800" @click="startEdit(q)">Edit</button>
                  <button class="text-xs text-green-600 hover:text-green-800" @click="startRenew(q)">Renew</button>
                  <button class="text-xs text-red-500 hover:text-red-700" @click="removeQualification(q.activity_id)">Remove</button>
                </div>
              </div>

              <!-- Site toggles for this qualification -->
              <div v-if="sites.length" class="px-4 pb-3 border-t border-gray-50 pt-2">
                <p class="text-xs text-gray-400 mb-1.5">Sites</p>
                <div class="flex flex-wrap gap-1.5">
                  <button
                    v-for="site in sites"
                    :key="site.id"
                    @click="toggleActivitySite(q.activity_id, site.id, instructorSitesForActivity(q.activity_id).includes(site.id))"
                    :class="instructorSitesForActivity(q.activity_id).includes(site.id)
                      ? 'bg-gray-900 text-white'
                      : 'bg-white text-gray-500 border border-gray-300 hover:border-gray-900'"
                    class="text-xs px-2.5 py-0.5 rounded-full transition-colors"
                  >
                    {{ site.name }}
                  </button>
                </div>
              </div>
            </div>

            <!-- Edit row -->
            <div v-else-if="editingQual === q.activity_id" class="px-4 py-3 space-y-3">
              <p class="text-xs font-semibold text-gray-600">Editing: {{ q.activity_name }}</p>
              <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
                <div>
                  <label class="block text-xs font-medium text-gray-600 mb-1">Level</label>
                  <select v-model="editForm.level" class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900">
                    <option value="supervising">Supervising</option>
                    <option value="basic">Basic</option>
                    <option value="training">Training</option>
                  </select>
                </div>
                <div>
                  <label class="block text-xs font-medium text-gray-600 mb-1">Qualified from</label>
                  <input v-model="editForm.qualified_at" type="date" class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
                </div>
                <div>
                  <label class="block text-xs font-medium text-gray-600 mb-1">Expires <span class="text-gray-400">(optional)</span></label>
                  <input v-model="editForm.expires_at" type="date" class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
                </div>
              </div>
              <div class="flex gap-2">
                <button :disabled="qualSaving" class="bg-gray-900 text-white text-xs font-medium px-3 py-1.5 rounded hover:bg-gray-800 disabled:opacity-50" @click="saveEdit(q.activity_id)">
                  {{ qualSaving ? 'Saving…' : 'Save' }}
                </button>
                <button class="text-xs text-gray-500 hover:text-gray-900 py-1.5" @click="cancelEdit">Cancel</button>
              </div>
            </div>

            <!-- Renew row -->
            <div v-else-if="renewingQual === q.activity_id" class="px-4 py-3 space-y-3">
              <p class="text-xs font-semibold text-gray-600">Renewing: {{ q.activity_name }}</p>
              <div class="flex items-end gap-3">
                <div>
                  <label class="block text-xs font-medium text-gray-600 mb-1">New expiry date</label>
                  <input v-model="renewExpiresAt" type="date" class="px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
                </div>
                <button :disabled="!renewExpiresAt || qualSaving" class="bg-green-700 text-white text-xs font-medium px-3 py-1.5 rounded hover:bg-green-800 disabled:opacity-50" @click="saveRenew(q)">
                  {{ qualSaving ? 'Saving…' : 'Confirm renewal' }}
                </button>
                <button class="text-xs text-gray-500 hover:text-gray-900 py-1.5" @click="cancelRenew">Cancel</button>
              </div>
            </div>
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
