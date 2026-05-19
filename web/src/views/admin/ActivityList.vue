<script setup>
import { ref, onMounted } from 'vue'
import client from '@/api/client.js'

const activities = ref([])
const sites = ref([])
const loading = ref(true)
const editing = ref(null)
const saving = ref(false)
const activitySites = ref({})
const qualRules = ref({})

const LEVELS = ['supervising', 'basic', 'training']
const levelLabel = { supervising: 'Supervising', basic: 'Basic', training: 'Training' }

onMounted(async () => {
  try {
    const [{ data: activitiesData }, { data: sitesData }] = await Promise.all([
      client.get('/admin/activities'),
      client.get('/admin/sites'),
    ])
    activities.value = activitiesData
    sites.value = sitesData
    await Promise.all(activitiesData.map(a => Promise.all([
      loadActivitySites(a.id),
      loadQualRules(a.id),
    ])))
  } finally {
    loading.value = false
  }
})

async function loadActivitySites(activityID) {
  const { data } = await client.get(`/admin/activities/${activityID}/sites`)
  activitySites.value[activityID] = data
}

async function loadQualRules(activityID) {
  const { data } = await client.get(`/admin/activities/${activityID}/qual-rules`)
  // Index by level for easy lookup
  const byLevel = {}
  for (const r of data) byLevel[r.qualification_level] = r
  qualRules.value[activityID] = byLevel
}

function ruleFor(activityID, level) {
  return qualRules.value[activityID]?.[level] ?? null
}

function startEdit(activity) {
  editing.value = { ...activity }
}

function cancelEdit() {
  editing.value = null
}

async function saveEdit() {
  saving.value = true
  try {
    const { data } = await client.put(`/admin/activities/${editing.value.id}`, editing.value)
    const idx = activities.value.findIndex(a => a.id === data.id)
    if (idx !== -1) activities.value[idx] = data
    editing.value = null
  } finally {
    saving.value = false
  }
}

const newActivity = ref(null)

function startNew() {
  newActivity.value = {
    name: '', description: '', min_instructors: 1, preferred_instructors: 2,
    max_participants: null, stations_count: 1,
  }
}

async function saveNew() {
  saving.value = true
  try {
    const { data } = await client.post('/admin/activities', newActivity.value)
    activities.value.push(data)
    activitySites.value[data.id] = []
    qualRules.value[data.id] = {}
    newActivity.value = null
  } finally {
    saving.value = false
  }
}

function siteLinked(activityID, siteID) {
  return (activitySites.value[activityID] ?? []).some(s => s.id === siteID)
}

async function toggleSite(activityID, siteID, linked) {
  if (linked) {
    await client.delete(`/admin/activities/${activityID}/sites/${siteID}`)
  } else {
    await client.post(`/admin/activities/${activityID}/sites/${siteID}`)
  }
  await loadActivitySites(activityID)
}

// Qual rule editing — edit one level at a time inline
const editingRule = ref(null) // { activityID, level, direct_stations, max_supervised_trainees }

function startEditRule(activityID, level) {
  const existing = ruleFor(activityID, level)
  editingRule.value = {
    activityID,
    level,
    direct_stations: existing?.direct_stations ?? defaultDirectStations(level),
    max_supervised_trainees: existing?.max_supervised_trainees ?? 0,
  }
}

function defaultDirectStations(level) {
  return level === 'training' ? 0 : 1
}

async function saveRule() {
  const r = editingRule.value
  await client.put(`/admin/activities/${r.activityID}/qual-rules/${r.level}`, {
    direct_stations: r.direct_stations,
    max_supervised_trainees: r.max_supervised_trainees,
  })
  await loadQualRules(r.activityID)
  editingRule.value = null
}

async function deleteRule(activityID, level) {
  await client.delete(`/admin/activities/${activityID}/qual-rules/${level}`)
  await loadQualRules(activityID)
}
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-semibold text-gray-900">Activities</h1>
      <button
        class="bg-gray-900 text-white text-sm font-medium px-4 py-2 rounded-md hover:bg-gray-800 transition-colors"
        @click="startNew"
      >
        Add activity
      </button>
    </div>

    <div class="space-y-3">
      <div v-if="loading" class="text-sm text-gray-400">Loading…</div>

      <!-- New activity form -->
      <div v-if="newActivity" class="bg-white border border-gray-300 rounded-lg p-5 space-y-4">
        <h2 class="text-sm font-semibold text-gray-900">New activity</h2>
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-4">
          <div>
            <label class="block text-xs font-medium text-gray-600 mb-1">Name</label>
            <input v-model="newActivity.name" type="text" required
              class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
          </div>
          <div>
            <label class="block text-xs font-medium text-gray-600 mb-1">Max participants</label>
            <input v-model.number="newActivity.max_participants" type="number" min="1"
              class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
          </div>
          <div>
            <label class="block text-xs font-medium text-gray-600 mb-1">Min instructors</label>
            <input v-model.number="newActivity.min_instructors" type="number" min="1" required
              class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
          </div>
          <div>
            <label class="block text-xs font-medium text-gray-600 mb-1">Preferred instructors</label>
            <input v-model.number="newActivity.preferred_instructors" type="number" min="1" required
              class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
          </div>
          <div>
            <label class="block text-xs font-medium text-gray-600 mb-1">Stations / ropes</label>
            <input v-model.number="newActivity.stations_count" type="number" min="1" required
              class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
            <p class="text-xs text-gray-400 mt-1">Number of simultaneous stations (e.g. ropes) that need staffing.</p>
          </div>
          <div class="sm:col-span-2">
            <label class="block text-xs font-medium text-gray-600 mb-1">Description</label>
            <textarea v-model="newActivity.description" rows="2"
              class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900 resize-none" />
          </div>
        </div>
        <div class="flex gap-3">
          <button :disabled="saving" @click="saveNew"
            class="bg-gray-900 text-white text-sm font-medium px-4 py-1.5 rounded hover:bg-gray-800 disabled:opacity-50">
            Save
          </button>
          <button @click="newActivity = null" class="text-sm text-gray-500 hover:text-gray-900">Cancel</button>
        </div>
      </div>

      <!-- Activity rows -->
      <div
        v-for="activity in activities"
        :key="activity.id"
        class="bg-white border border-gray-200 rounded-lg p-5"
      >
        <template v-if="editing?.id === activity.id">
          <div class="grid grid-cols-1 sm:grid-cols-2 gap-4 mb-4">
            <div>
              <label class="block text-xs font-medium text-gray-600 mb-1">Name</label>
              <input v-model="editing.name" type="text"
                class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
            </div>
            <div>
              <label class="block text-xs font-medium text-gray-600 mb-1">Max participants</label>
              <input v-model.number="editing.max_participants" type="number" min="1"
                class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
            </div>
            <div>
              <label class="block text-xs font-medium text-gray-600 mb-1">Min instructors</label>
              <input v-model.number="editing.min_instructors" type="number" min="1"
                class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
            </div>
            <div>
              <label class="block text-xs font-medium text-gray-600 mb-1">Preferred instructors</label>
              <input v-model.number="editing.preferred_instructors" type="number" min="1"
                class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
            </div>
            <div>
              <label class="block text-xs font-medium text-gray-600 mb-1">Stations / ropes</label>
              <input v-model.number="editing.stations_count" type="number" min="1"
                class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
            </div>
            <div class="sm:col-span-2">
              <label class="block text-xs font-medium text-gray-600 mb-1">Description</label>
              <textarea v-model="editing.description" rows="2"
                class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900 resize-none" />
            </div>
          </div>
          <div class="flex gap-3">
            <button :disabled="saving" @click="saveEdit"
              class="bg-gray-900 text-white text-sm font-medium px-4 py-1.5 rounded hover:bg-gray-800 disabled:opacity-50">
              Save
            </button>
            <button @click="cancelEdit" class="text-sm text-gray-500 hover:text-gray-900">Cancel</button>
          </div>
        </template>

        <template v-else>
          <div class="flex items-start justify-between">
            <div>
              <h2 class="text-sm font-semibold text-gray-900">{{ activity.name }}</h2>
              <p v-if="activity.description" class="text-sm text-gray-500 mt-0.5">{{ activity.description }}</p>
              <p class="text-xs text-gray-400 mt-1">
                {{ activity.stations_count }} station{{ activity.stations_count !== 1 ? 's' : '' }}
                · Min {{ activity.min_instructors }} · Preferred {{ activity.preferred_instructors }} instructors
                <template v-if="activity.max_participants">
                  · Max {{ activity.max_participants }} participants
                </template>
              </p>
            </div>
            <button @click="startEdit(activity)" class="text-xs text-gray-400 hover:text-gray-900">Edit</button>
          </div>

          <!-- Sites -->
          <div v-if="sites.length" class="mt-4 pt-4 border-t border-gray-100">
            <p class="text-xs font-medium text-gray-500 mb-2">Available at</p>
            <div class="flex flex-wrap gap-2">
              <button
                v-for="site in sites"
                :key="site.id"
                @click="toggleSite(activity.id, site.id, siteLinked(activity.id, site.id))"
                :class="siteLinked(activity.id, site.id)
                  ? 'bg-gray-900 text-white'
                  : 'bg-white text-gray-600 border border-gray-300 hover:border-gray-900'"
                class="text-xs px-3 py-1 rounded-full transition-colors"
              >
                {{ site.name }}
              </button>
            </div>
          </div>

          <!-- Qualification rules -->
          <div class="mt-4 pt-4 border-t border-gray-100">
            <p class="text-xs font-medium text-gray-500 mb-2">Staffing rules per qualification</p>
            <p class="text-xs text-gray-400 mb-3">
              Configure how many stations each qualification level covers and how many trainees a supervisor can enable.
              Leave unconfigured to use defaults (supervising/basic cover 1 station; training cannot run alone).
            </p>
            <table class="w-full text-xs">
              <thead>
                <tr class="text-left text-gray-400 border-b border-gray-100">
                  <th class="pb-1.5 font-normal">Level</th>
                  <th class="pb-1.5 font-normal">Stations (direct)</th>
                  <th class="pb-1.5 font-normal">Max trainees supervised</th>
                  <th class="pb-1.5 font-normal"></th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="level in LEVELS" :key="level" class="border-b border-gray-50">
                  <td class="py-2 font-medium text-gray-700">{{ levelLabel[level] }}</td>

                  <template v-if="editingRule?.activityID === activity.id && editingRule?.level === level">
                    <td class="py-2 pr-2">
                      <input v-model.number="editingRule.direct_stations" type="number" min="0"
                        class="w-16 px-2 py-1 border border-gray-300 rounded text-xs focus:outline-none focus:ring-1 focus:ring-gray-900" />
                    </td>
                    <td class="py-2 pr-2">
                      <input v-model.number="editingRule.max_supervised_trainees" type="number" min="0"
                        class="w-16 px-2 py-1 border border-gray-300 rounded text-xs focus:outline-none focus:ring-1 focus:ring-gray-900" />
                    </td>
                    <td class="py-2 text-right whitespace-nowrap">
                      <button @click="saveRule" class="text-green-600 hover:text-green-800 mr-2">Save</button>
                      <button @click="editingRule = null" class="text-gray-400 hover:text-gray-700">Cancel</button>
                    </td>
                  </template>

                  <template v-else>
                    <td class="py-2 text-gray-600">
                      <span v-if="ruleFor(activity.id, level)">{{ ruleFor(activity.id, level).direct_stations }}</span>
                      <span v-else class="text-gray-300">{{ defaultDirectStations(level) }} (default)</span>
                    </td>
                    <td class="py-2 text-gray-600">
                      <span v-if="ruleFor(activity.id, level)">{{ ruleFor(activity.id, level).max_supervised_trainees }}</span>
                      <span v-else class="text-gray-300">0 (default)</span>
                    </td>
                    <td class="py-2 text-right whitespace-nowrap">
                      <button @click="startEditRule(activity.id, level)" class="text-blue-500 hover:text-blue-700 mr-2">Edit</button>
                      <button v-if="ruleFor(activity.id, level)" @click="deleteRule(activity.id, level)"
                        class="text-red-400 hover:text-red-600">Reset</button>
                    </td>
                  </template>
                </tr>
              </tbody>
            </table>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>
