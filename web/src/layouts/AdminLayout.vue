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

const nav = [
  { name: 'Dashboard',   to: { name: 'admin-dashboard' }, exact: true },
  { name: 'Enquiries',   to: { name: 'admin-enquiries' } },
  { name: 'Instructors', to: { name: 'admin-instructors' } },
  { name: 'Activities',  to: { name: 'admin-activities' } },
  { name: 'Sites',       to: { name: 'admin-sites' } },
  { name: 'Settings',    to: { name: 'admin-settings' } },
]
</script>

<template>
  <div class="min-h-screen flex flex-col md:flex-row">

    <!-- Mobile top bar -->
    <header class="md:hidden flex items-center justify-between bg-gray-900 text-white px-4 py-3">
      <span class="text-base font-semibold">Belay <span class="text-xs text-gray-400 font-normal">Admin</span></span>
      <button class="p-1 rounded text-gray-300 hover:text-white" @click="menuOpen = !menuOpen" aria-label="Toggle menu">
        <svg v-if="!menuOpen" class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M4 6h16M4 12h16M4 18h16" />
        </svg>
        <svg v-else class="w-6 h-6" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M6 18L18 6M6 6l12 12" />
        </svg>
      </button>
    </header>

    <!-- Mobile nav drawer -->
    <div v-if="menuOpen" class="md:hidden bg-gray-900 text-white px-3 pb-4 space-y-1">
      <RouterLink
        v-for="item in nav"
        :key="item.name"
        :to="item.to"
        class="flex items-center px-3 py-2 text-sm rounded-md text-gray-300 hover:bg-gray-800 hover:text-white"
        :active-class="item.exact ? '' : 'bg-gray-800 text-white'"
        exact-active-class="bg-gray-800 text-white"
        @click="menuOpen = false"
      >
        {{ item.name }}
      </RouterLink>
      <div class="pt-3 mt-3 border-t border-gray-700 flex items-center justify-between">
        <p class="text-xs text-gray-400 truncate">{{ auth.user?.email }}</p>
        <button class="text-xs text-gray-400 hover:text-white" @click="logout">Sign out</button>
      </div>
    </div>

    <!-- Desktop sidebar -->
    <aside class="hidden md:flex w-56 bg-gray-900 text-white flex-col shrink-0 min-h-screen">
      <div class="px-5 py-6 border-b border-gray-700">
        <span class="text-lg font-semibold">Belay</span>
        <span class="block text-xs text-gray-400 mt-0.5">Admin</span>
      </div>
      <nav class="flex-1 px-3 py-4 space-y-1">
        <RouterLink
          v-for="item in nav"
          :key="item.name"
          :to="item.to"
          class="flex items-center px-3 py-2 text-sm rounded-md text-gray-300 hover:bg-gray-800 hover:text-white transition-colors"
          :active-class="item.exact ? '' : 'bg-gray-800 text-white'"
          exact-active-class="bg-gray-800 text-white"
        >
          {{ item.name }}
        </RouterLink>
      </nav>
      <div class="px-4 py-4 border-t border-gray-700">
        <p class="text-xs text-gray-400 truncate mb-2">{{ auth.user?.email }}</p>
        <button class="text-xs text-gray-400 hover:text-white transition-colors" @click="logout">Sign out</button>
      </div>
    </aside>

    <!-- Main content -->
    <div class="flex-1 flex flex-col overflow-hidden">
      <main class="flex-1 overflow-y-auto bg-gray-50 p-4 md:p-8">
        <RouterView />
      </main>
    </div>
  </div>
</template>
