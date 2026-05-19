<script setup>
import { ref, watch, onMounted } from 'vue'
import { RouterLink } from 'vue-router'
import client from '@/api/client.js'
import { formatDate } from '@/utils/date.js'

const enquiries = ref([])
const loading = ref(true)
const statusFilter = ref('')

const statuses = ['', 'new', 'canvassing', 'staffable', 'confirmed', 'declined', 'cancelled']

const statusColour = {
  new:        'bg-gray-100 text-gray-700',
  canvassing: 'bg-blue-100 text-blue-700',
  staffable:  'bg-green-100 text-green-700',
  confirmed:  'bg-emerald-100 text-emerald-700',
  declined:   'bg-red-100 text-red-700',
  cancelled:  'bg-gray-100 text-gray-500',
}

async function load() {
  loading.value = true
  try {
    const { data } = await client.get('/admin/enquiries', {
      params: statusFilter.value ? { status: statusFilter.value } : {},
    })
    enquiries.value = data
  } finally {
    loading.value = false
  }
}

onMounted(load)
watch(statusFilter, load)
</script>

<template>
  <div>
    <div class="flex items-center justify-between mb-6">
      <h1 class="text-2xl font-semibold text-gray-900">Enquiries</h1>
    </div>

    <!-- Filter -->
    <div class="flex gap-2 mb-6 flex-wrap">
      <button
        v-for="s in statuses"
        :key="s"
        :class="[
          'text-xs font-medium px-3 py-1.5 rounded-full border transition-colors',
          statusFilter === s
            ? 'bg-gray-900 text-white border-gray-900'
            : 'bg-white text-gray-600 border-gray-300 hover:border-gray-600',
        ]"
        @click="statusFilter = s"
      >
        {{ s === '' ? 'All' : s }}
      </button>
    </div>

    <div class="bg-white border border-gray-200 rounded-lg overflow-hidden">
      <div v-if="loading" class="px-5 py-10 text-sm text-gray-400">Loading…</div>

      <div v-else-if="enquiries.length === 0" class="px-5 py-10 text-sm text-gray-400">
        No enquiries found.
      </div>

      <div v-else class="overflow-x-auto">
      <table class="w-full text-sm min-w-[640px]">
        <thead class="bg-gray-50 border-b border-gray-200">
          <tr>
            <th class="px-5 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wide">Group</th>
            <th class="px-5 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wide">Activities</th>
            <th class="px-5 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wide">Date</th>
            <th class="px-5 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wide">Participants</th>
            <th class="px-5 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wide">Contact</th>
            <th class="px-5 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wide">Received</th>
            <th class="px-5 py-3 text-left text-xs font-semibold text-gray-500 uppercase tracking-wide">Status</th>
          </tr>
        </thead>
        <tbody class="divide-y divide-gray-100">
          <tr
            v-for="enq in enquiries"
            :key="enq.id"
            class="hover:bg-gray-50"
          >
            <td class="px-5 py-3">
              <RouterLink
                :to="{ name: 'admin-enquiry-detail', params: { id: enq.id } }"
                class="font-medium text-gray-900 hover:underline"
              >
                {{ enq.group_name }}
              </RouterLink>
            </td>
            <td class="px-5 py-3 text-gray-600 text-xs">{{ enq.activity_names.join(', ') || '—' }}</td>
            <td class="px-5 py-3 text-gray-600">{{ formatDate(enq.requested_date) }}</td>
            <td class="px-5 py-3 text-gray-600">{{ enq.participant_count }}</td>
            <td class="px-5 py-3 text-gray-600">{{ enq.contact_name }}</td>
            <td class="px-5 py-3 text-gray-500 text-xs">{{ formatDate(enq.created_at.slice(0, 10)) }}</td>
            <td class="px-5 py-3">
              <span :class="['text-xs font-medium px-2 py-0.5 rounded-full', statusColour[enq.status]]">
                {{ enq.status }}
              </span>
            </td>
          </tr>
        </tbody>
      </table>
      </div>
    </div>
  </div>
</template>
