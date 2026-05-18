<script setup>
import { useAuthStore } from '@/stores/auth.js'
import { useRouter } from 'vue-router'

const auth = useAuthStore()
const router = useRouter()

async function logout() {
  await auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <div class="min-h-screen bg-gray-50">
    <header class="bg-white border-b border-gray-200">
      <div class="max-w-4xl mx-auto px-4 py-4 flex items-center justify-between">
        <span class="text-xl font-semibold text-gray-900">Belay</span>
        <nav class="flex items-center gap-6">
          <RouterLink
            :to="{ name: 'instructor-profile' }"
            class="text-sm text-gray-600 hover:text-gray-900"
            active-class=""
            exact-active-class="text-gray-900 font-medium"
          >
            My Profile
          </RouterLink>
          <RouterLink
            :to="{ name: 'instructor-bookings' }"
            class="text-sm text-gray-600 hover:text-gray-900"
            active-class="text-gray-900 font-medium"
          >
            My Bookings
          </RouterLink>
          <RouterLink
            :to="{ name: 'instructor-qualifications' }"
            class="text-sm text-gray-600 hover:text-gray-900"
            active-class="text-gray-900 font-medium"
          >
            My Qualifications
          </RouterLink>
          <span class="text-gray-300">|</span>
          <span class="text-sm text-gray-500">{{ auth.user?.email }}</span>
          <button
            class="text-sm text-gray-500 hover:text-gray-900"
            @click="logout"
          >
            Sign out
          </button>
        </nav>
      </div>
    </header>

    <main class="max-w-4xl mx-auto px-4 py-10">
      <RouterView />
    </main>
  </div>
</template>
