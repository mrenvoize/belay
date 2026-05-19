<script setup>
import { ref } from 'vue'
import { useAuthStore } from '@/stores/auth.js'
import { useRouter } from 'vue-router'

const auth = useAuthStore()
const router = useRouter()
const menuOpen = ref(false)

async function logout() {
  await auth.logout()
  router.push({ name: 'login' })
}
</script>

<template>
  <div class="min-h-screen bg-gray-50">
    <header class="bg-white border-b border-gray-200">
      <div class="max-w-4xl mx-auto px-4 py-3 flex items-center justify-between">
        <span class="text-lg font-semibold text-gray-900">Belay</span>

        <!-- Desktop nav -->
        <nav class="hidden sm:flex items-center gap-4 md:gap-6 flex-wrap">
          <RouterLink :to="{ name: 'instructor-profile' }" class="text-sm text-gray-600 hover:text-gray-900" active-class="" exact-active-class="text-gray-900 font-medium">My Profile</RouterLink>
          <RouterLink :to="{ name: 'instructor-bookings' }" class="text-sm text-gray-600 hover:text-gray-900" active-class="text-gray-900 font-medium">My Bookings</RouterLink>
          <RouterLink :to="{ name: 'instructor-polls' }" class="text-sm text-gray-600 hover:text-gray-900" active-class="text-gray-900 font-medium">Active Polls</RouterLink>
          <span class="text-gray-300 hidden md:inline">|</span>
          <span class="text-sm text-gray-500 hidden md:inline">{{ auth.user?.email }}</span>
          <button class="text-sm text-gray-500 hover:text-gray-900" @click="logout">Sign out</button>
        </nav>

        <!-- Mobile hamburger -->
        <button class="sm:hidden p-1 rounded text-gray-500 hover:text-gray-900" @click="menuOpen = !menuOpen" aria-label="Toggle menu">
          <svg v-if="!menuOpen" class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16" />
          </svg>
          <svg v-else class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>
      </div>

      <!-- Mobile menu -->
      <div v-if="menuOpen" class="sm:hidden border-t border-gray-100 px-4 py-3 space-y-2 bg-white">
        <RouterLink :to="{ name: 'instructor-profile' }" class="block text-sm py-1.5 text-gray-700 hover:text-gray-900" exact-active-class="font-medium text-gray-900" @click="menuOpen = false">My Profile</RouterLink>
        <RouterLink :to="{ name: 'instructor-bookings' }" class="block text-sm py-1.5 text-gray-700 hover:text-gray-900" active-class="font-medium text-gray-900" @click="menuOpen = false">My Bookings</RouterLink>
        <RouterLink :to="{ name: 'instructor-polls' }" class="block text-sm py-1.5 text-gray-700 hover:text-gray-900" active-class="font-medium text-gray-900" @click="menuOpen = false">Active Polls</RouterLink>
        <div class="pt-2 border-t border-gray-100 flex items-center justify-between">
          <span class="text-xs text-gray-400">{{ auth.user?.email }}</span>
          <button class="text-sm text-gray-500 hover:text-gray-900" @click="logout">Sign out</button>
        </div>
      </div>
    </header>

    <main class="max-w-4xl mx-auto px-4 py-6 md:py-10">
      <RouterView />
    </main>
  </div>
</template>
