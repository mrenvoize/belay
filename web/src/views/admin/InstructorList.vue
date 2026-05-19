<script setup>
import { ref, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import client from '@/api/client.js'

const instructors = ref([])
const loading = ref(true)
const showInactive = ref(false)

async function load() {
  loading.value = true
  try {
    const { data } = await client.get('/admin/instructors', {
      params: { active: !showInactive.value },
    })
    instructors.value = data
  } finally {
    loading.value = false
  }
}

async function deactivate(id) {
  if (!window.confirm('Deactivate this instructor?')) return
  await client.delete(`/admin/instructors/${id}`)
  await load()
}

onMounted(load)
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-semibold text-gray-900">Instructors</h1>
      <RouterLink
        :to="{ name: 'admin-instructor-new' }"
        class="bg-gray-900 text-white text-sm font-medium px-4 py-2 rounded-md hover:bg-gray-800 transition-colors"
      >
        Add instructor
      </RouterLink>
    </div>

    <label class="flex items-center gap-2 text-sm text-gray-600 mb-5">
      <input v-model="showInactive" type="checkbox" class="rounded" @change="load" />
      Show inactive instructors
    </label>

    <div class="bg-white border border-gray-200 rounded-lg overflow-hidden">
      <div v-if="loading" class="px-5 py-10 text-sm text-gray-400">Loading…</div>
      <div v-else-if="instructors.length === 0" class="px-5 py-10 text-sm text-gray-400">
        No instructors found.
      </div>
      <div v-else class="overflow-x-auto">
      <table class="w-full text-sm min-w-[540px]">
        <thead class="bg-gray-50 border-b border-gray-200">
          <tr>
            <th class="px-5 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wide">Name</th>
            <th class="px-5 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wide">Email</th>
            <th class="px-5 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wide">Notifications</th>
            <th class="px-5 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wide">Status</th>
            <th class="px-5 py-3"></th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100">
          <tr v-for="instr in instructors" :key="instr.id" class="hover:bg-gray-50">
            <td class="px-5 py-3 font-medium text-gray-900">{{ instr.name }}</td>
            <td class="px-5 py-3 text-gray-600">{{ instr.email }}</td>
            <td class="px-5 py-3 text-gray-600 capitalize">{{ instr.notification_channel }}</td>
            <td class="px-5 py-3">
              <span :class="instr.active ? 'text-green-600' : 'text-gray-400'" class="text-xs font-medium">
                {{ instr.active ? 'Active' : 'Inactive' }}
              </span>
            </td>
            <td class="px-5 py-3 text-right space-x-3">
              <RouterLink
                :to="{ name: 'admin-instructor-edit', params: { id: instr.id } }"
                class="text-xs text-gray-500 hover:text-gray-900"
              >
                Edit
              </RouterLink>
              <button
                v-if="instr.active"
                class="text-xs text-red-500 hover:text-red-700"
                @click="deactivate(instr.id)"
              >
                Deactivate
              </button>
            </td>
          </tr>
        </tbody>
      </table>
      </div>
    </div>
  </div>
</template>
