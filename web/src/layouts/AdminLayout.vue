<script setup>
import { useAuthStore } from '@/stores/auth.js'
import { useRouter } from 'vue-router'

const auth = useAuthStore()
const router = useRouter()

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
  <div class="min-h-screen flex">
    <!-- Sidebar -->
    <aside class="w-56 bg-gray-900 text-white flex flex-col shrink-0">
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
        <button
          class="text-xs text-gray-400 hover:text-white transition-colors"
          @click="logout"
        >
          Sign out
        </button>
      </div>
    </aside>

    <!-- Main content -->
    <div class="flex-1 flex flex-col overflow-hidden">
      <main class="flex-1 overflow-y-auto bg-gray-50 p-8">
        <RouterView />
      </main>
    </div>
  </div>
</template>
