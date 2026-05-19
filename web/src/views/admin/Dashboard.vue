<script setup>
import { ref, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import client from '@/api/client.js'
import { formatDate } from '@/utils/date.js'

const stats = ref({ new: 0, canvassing: 0, staffable: 0, confirmed: 0 })
const recentEnquiries = ref([])
const loading = ref(true)

onMounted(async () => {
  try {
    const [newRes, canvassingRes, staffableRes, confirmedRes] = await Promise.all([
      client.get('/admin/enquiries', { params: { status: 'new' } }),
      client.get('/admin/enquiries', { params: { status: 'canvassing' } }),
      client.get('/admin/enquiries', { params: { status: 'staffable' } }),
      client.get('/admin/enquiries', { params: { status: 'confirmed' } }),
    ])
    stats.value = {
      new: newRes.data.length,
      canvassing: canvassingRes.data.length,
      staffable: staffableRes.data.length,
      confirmed: confirmedRes.data.length,
    }
    recentEnquiries.value = [
      ...newRes.data,
      ...canvassingRes.data,
      ...staffableRes.data,
    ].slice(0, 5)
  } finally {
    loading.value = false
  }
})

const statusColour = {
  new:        'bg-gray-100 text-gray-700',
  canvassing: 'bg-blue-100 text-blue-700',
  staffable:  'bg-green-100 text-green-700',
  confirmed:  'bg-emerald-100 text-emerald-700',
  declined:   'bg-red-100 text-red-700',
  cancelled:  'bg-gray-100 text-gray-500',
}
</script>

<template>
  <div>
    <h1 class="text-2xl font-semibold text-gray-900 mb-8">Dashboard</h1>

    <!-- Stats -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4 mb-10">
      <div
        v-for="(count, status) in stats"
        :key="status"
        class="bg-white border border-gray-200 rounded-lg p-5"
      >
        <p class="text-2xl font-semibold text-gray-900">{{ count }}</p>
        <p class="text-sm text-gray-500 capitalize mt-0.5">{{ status }}</p>
      </div>
    </div>

    <!-- Recent activity -->
    <div class="bg-white border border-gray-200 rounded-lg">
      <div class="px-5 py-4 border-b border-gray-100 flex items-center justify-between">
        <h2 class="text-sm font-semibold text-gray-900">Recent enquiries needing attention</h2>
        <RouterLink :to="{ name: 'admin-enquiries' }" class="text-xs text-gray-500 hover:text-gray-900">
          View all →
        </RouterLink>
      </div>

      <div v-if="loading" class="px-5 py-8 text-sm text-gray-400">Loading…</div>

      <div v-else-if="recentEnquiries.length === 0" class="px-5 py-8 text-sm text-gray-400">
        No open enquiries.
      </div>

      <ul v-else class="divide-y divide-gray-100">
        <li
          v-for="enq in recentEnquiries"
          :key="enq.id"
          class="px-5 py-3 flex items-center justify-between hover:bg-gray-50"
        >
          <div>
            <RouterLink
              :to="{ name: 'admin-enquiry-detail', params: { id: enq.id } }"
              class="text-sm font-medium text-gray-900 hover:underline"
            >
              {{ enq.group_name }}
            </RouterLink>
            <p class="text-xs text-gray-500">{{ formatDate(enq.requested_date) }} · {{ enq.participant_count }} participants</p>
          </div>
          <span :class="['text-xs font-medium px-2 py-0.5 rounded-full', statusColour[enq.status]]">
            {{ enq.status }}
          </span>
        </li>
      </ul>
    </div>
  </div>
</template>
