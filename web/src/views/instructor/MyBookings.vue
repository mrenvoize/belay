<script setup>
import { ref, onMounted } from 'vue'
import client from '@/api/client.js'

const bookings = ref([])
const loading = ref(true)

onMounted(async () => {
  try {
    const { data } = await client.get('/instructor/bookings')
    bookings.value = data
  } finally {
    loading.value = false
  }
})

function formatDate(dateStr) {
  return new Date(dateStr).toLocaleDateString('en-GB', {
    weekday: 'long', year: 'numeric', month: 'long', day: 'numeric',
  })
}
</script>

<template>
  <div>
    <h1 class="text-2xl font-semibold text-gray-900 mb-8">My bookings</h1>

    <div v-if="loading" class="text-sm text-gray-400">Loading…</div>

    <div v-else-if="bookings.length === 0" class="text-sm text-gray-400">
      You have no confirmed bookings yet.
    </div>

    <div v-else class="space-y-4">
      <div
        v-for="booking in bookings"
        :key="booking.id"
        class="bg-white border border-gray-200 rounded-lg p-5"
      >
        <div class="flex items-start justify-between">
          <div>
            <p class="text-sm font-semibold text-gray-900">{{ booking.group_name }}</p>
            <p class="text-sm text-gray-500 mt-0.5">{{ formatDate(booking.requested_date) }}</p>
            <p class="text-xs text-gray-400 mt-1">{{ booking.participant_count }} participants</p>
          </div>
          <span class="text-xs bg-emerald-100 text-emerald-700 font-medium px-2 py-0.5 rounded-full">
            Confirmed
          </span>
        </div>
      </div>
    </div>
  </div>
</template>
