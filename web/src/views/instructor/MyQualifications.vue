<script setup>
import { ref, computed, onMounted } from 'vue'
import client from '@/api/client.js'
import { formatDate } from '@/utils/date.js'

const qualifications = ref([])
const activities = ref([])
const loading = ref(true)

onMounted(async () => {
  try {
    const [qualsRes, activitiesRes] = await Promise.all([
      client.get('/instructor/qualifications'),
      client.get('/instructor/activities'),
    ])
    qualifications.value = qualsRes.data ?? []
    activities.value = activitiesRes.data ?? []
  } finally {
    loading.value = false
  }
})

const qualifiedActivityIds = computed(() => new Set(qualifications.value.map(q => q.activity_id)))

const unqualifiedActivities = computed(() =>
  activities.value.filter(a => !qualifiedActivityIds.value.has(a.id))
)

function expiryStatus(q) {
  if (!q.expires_at) return 'none'
  const expires = new Date(q.expires_at)
  const now = new Date()
  const daysLeft = Math.floor((expires - now) / (1000 * 60 * 60 * 24))
  if (daysLeft < 0) return 'expired'
  if (daysLeft < 90) return 'expiring'
  return 'valid'
}

function expiryBadgeClass(q) {
  const status = expiryStatus(q)
  if (status === 'expired') return 'bg-red-100 text-red-700'
  if (status === 'expiring') return 'bg-amber-100 text-amber-700'
  return 'bg-green-100 text-green-700'
}

function expiryLabel(q) {
  if (!q.expires_at) return null
  const status = expiryStatus(q)
  const d = formatDate(q.expires_at)
  if (status === 'expired') return `Expired ${d}`
  if (status === 'expiring') return `Expires ${d}`
  return `Valid until ${d}`
}

function levelLabel(level) {
  return { supervising: 'Supervising', basic: 'Basic', training: 'Training' }[level] ?? level
}
</script>

<template>
  <div>
    <h1 class="text-2xl font-semibold text-gray-900 mb-8">My Qualifications</h1>

    <div v-if="loading" class="text-sm text-gray-400">Loading…</div>

    <template v-else>
      <!-- Current qualifications -->
      <section class="mb-10">
        <h2 class="text-base font-semibold text-gray-900 mb-4">Current qualifications</h2>

        <div v-if="qualifications.length" class="space-y-2">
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
        <p v-else class="text-sm text-gray-400">No qualifications recorded yet. Contact an admin to update your record.</p>
      </section>

      <!-- Activities available to enrol in -->
      <section v-if="unqualifiedActivities.length" class="pt-8 border-t border-gray-200">
        <h2 class="text-base font-semibold text-gray-900 mb-2">Other activities available</h2>
        <p class="text-sm text-gray-500 mb-4">
          These activities are offered by your organisation. If you'd like to train for any of them, speak to an admin.
        </p>
        <div class="space-y-2">
          <div
            v-for="a in unqualifiedActivities"
            :key="a.id"
            class="flex items-start bg-white border border-gray-200 rounded-lg px-4 py-3 text-sm"
          >
            <div>
              <span class="font-medium text-gray-900">{{ a.name }}</span>
              <span v-if="a.description" class="ml-2 text-gray-500">{{ a.description }}</span>
            </div>
          </div>
        </div>
      </section>
    </template>
  </div>
</template>
