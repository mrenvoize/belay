<script setup>
import { ref, onMounted } from 'vue'
import client from '@/api/client.js'

const activities = ref([])
const loading = ref(true)
const editing = ref(null)
const saving = ref(false)

onMounted(async () => {
  try {
    const { data } = await client.get('/admin/activities')
    activities.value = data
  } finally {
    loading.value = false
  }
})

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
    name: '', description: '', min_instructors: 1, preferred_instructors: 2, max_participants: null,
  }
}

async function saveNew() {
  saving.value = true
  try {
    const { data } = await client.post('/admin/activities', newActivity.value)
    activities.value.push(data)
    newActivity.value = null
  } finally {
    saving.value = false
  }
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
                Min {{ activity.min_instructors }} · Preferred {{ activity.preferred_instructors }} instructors
                <template v-if="activity.max_participants">
                  · Max {{ activity.max_participants }} participants
                </template>
              </p>
            </div>
            <button @click="startEdit(activity)" class="text-xs text-gray-400 hover:text-gray-900">Edit</button>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>
