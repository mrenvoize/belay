import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import client from '@/api/client.js'

export const useAuthStore = defineStore('auth', () => {
  const user = ref(null)
  const loading = ref(false)
  const initialized = ref(false)

  const isAdmin = computed(() => user.value?.role === 'admin')
  const isInstructor = computed(() => user.value?.role === 'instructor')
  const isLoggedIn = computed(() => user.value !== null)

  async function fetchMe() {
    loading.value = true
    try {
      const { data } = await client.get('/auth/me')
      user.value = data
    } catch {
      user.value = null
    } finally {
      loading.value = false
      initialized.value = true
    }
  }

  async function requestMagicLink(email) {
    await client.post('/auth/magic-link', { email })
  }

  async function logout() {
    await client.post('/auth/logout')
    user.value = null
  }

  return { user, loading, initialized, isAdmin, isInstructor, isLoggedIn, fetchMe, requestMagicLink, logout }
})
