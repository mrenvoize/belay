<script setup>
import { ref, onMounted } from 'vue'
import client from '@/api/client.js'

const sites = ref([])
const loading = ref(true)
const editing = ref(null)
const saving = ref(false)
const newSite = ref(null)

onMounted(async () => {
  try {
    const { data } = await client.get('/admin/sites')
    sites.value = data
  } finally {
    loading.value = false
  }
})

async function saveEdit() {
  saving.value = true
  try {
    const { data } = await client.put(`/admin/sites/${editing.value.id}`, editing.value)
    const idx = sites.value.findIndex(s => s.id === data.id)
    if (idx !== -1) sites.value[idx] = data
    editing.value = null
  } finally {
    saving.value = false
  }
}

async function saveNew() {
  saving.value = true
  try {
    const { data } = await client.post('/admin/sites', newSite.value)
    sites.value.push(data)
    newSite.value = null
  } finally {
    saving.value = false
  }
}

async function deleteSite(id) {
  if (!window.confirm('Delete this site? This cannot be undone.')) return
  await client.delete(`/admin/sites/${id}`)
  sites.value = sites.value.filter(s => s.id !== id)
}
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-semibold text-gray-900">Sites</h1>
      <button
        class="bg-gray-900 text-white text-sm font-medium px-4 py-2 rounded-md hover:bg-gray-800 transition-colors"
        @click="newSite = { name: '', address: '' }"
      >
        Add site
      </button>
    </div>

    <div class="space-y-3">
      <div v-if="loading" class="text-sm text-gray-400">Loading…</div>

      <div v-if="newSite" class="bg-white border border-gray-300 rounded-lg p-5 space-y-4">
        <h2 class="text-sm font-semibold text-gray-900">New site</h2>
        <div>
          <label class="block text-xs font-medium text-gray-600 mb-1">Name</label>
          <input v-model="newSite.name" type="text" required
            class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
        </div>
        <div>
          <label class="block text-xs font-medium text-gray-600 mb-1">Address <span class="text-gray-400">(optional)</span></label>
          <textarea v-model="newSite.address" rows="2"
            class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900 resize-none" />
        </div>
        <div class="flex gap-3">
          <button :disabled="saving" @click="saveNew"
            class="bg-gray-900 text-white text-sm font-medium px-4 py-1.5 rounded hover:bg-gray-800 disabled:opacity-50">
            Save
          </button>
          <button @click="newSite = null" class="text-sm text-gray-500 hover:text-gray-900">Cancel</button>
        </div>
      </div>

      <div v-for="site in sites" :key="site.id" class="bg-white border border-gray-200 rounded-lg p-5">
        <template v-if="editing?.id === site.id">
          <div class="space-y-3 mb-4">
            <div>
              <label class="block text-xs font-medium text-gray-600 mb-1">Name</label>
              <input v-model="editing.name" type="text"
                class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
            </div>
            <div>
              <label class="block text-xs font-medium text-gray-600 mb-1">Address</label>
              <textarea v-model="editing.address" rows="2"
                class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900 resize-none" />
            </div>
          </div>
          <div class="flex gap-3">
            <button :disabled="saving" @click="saveEdit"
              class="bg-gray-900 text-white text-sm font-medium px-4 py-1.5 rounded hover:bg-gray-800 disabled:opacity-50">
              Save
            </button>
            <button @click="editing = null" class="text-sm text-gray-500 hover:text-gray-900">Cancel</button>
          </div>
        </template>
        <template v-else>
          <div class="flex items-start justify-between">
            <div>
              <h2 class="text-sm font-semibold text-gray-900">{{ site.name }}</h2>
              <p v-if="site.address" class="text-sm text-gray-500 mt-0.5 whitespace-pre-line">{{ site.address }}</p>
            </div>
            <div class="flex gap-3">
              <button @click="editing = { ...site }" class="text-xs text-gray-400 hover:text-gray-900">Edit</button>
              <button @click="deleteSite(site.id)" class="text-xs text-red-400 hover:text-red-700">Delete</button>
            </div>
          </div>
        </template>
      </div>
    </div>
  </div>
</template>
