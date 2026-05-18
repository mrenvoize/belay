<script setup>
import { ref } from 'vue'
import { useAuthStore } from '@/stores/auth.js'

const auth = useAuthStore()
const email = ref('')
const submitted = ref(false)
const error = ref('')
const loading = ref(false)

async function submit() {
  error.value = ''
  loading.value = true
  try {
    await auth.requestMagicLink(email.value)
    submitted.value = true
  } catch {
    error.value = 'Something went wrong. Please try again.'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="min-h-screen bg-gray-50 flex items-center justify-center px-4">
    <div class="w-full max-w-sm">
      <h1 class="text-2xl font-semibold text-gray-900 text-center mb-2">Sign in to Belay</h1>
      <p class="text-sm text-gray-500 text-center mb-8">We'll send you a sign-in link by email.</p>

      <div v-if="submitted" class="bg-green-50 border border-green-200 rounded-lg p-5 text-center">
        <p class="text-sm text-green-800 font-medium">Check your inbox</p>
        <p class="text-sm text-green-700 mt-1">
          If <strong>{{ email }}</strong> is registered, a sign-in link is on its way.
        </p>
      </div>

      <form v-else class="space-y-4" @submit.prevent="submit">
        <div>
          <label for="email" class="block text-sm font-medium text-gray-700 mb-1">Email address</label>
          <input
            id="email"
            v-model="email"
            type="email"
            required
            autocomplete="email"
            class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm shadow-sm focus:outline-none focus:ring-2 focus:ring-gray-900 focus:border-transparent"
            placeholder="you@example.com"
          />
        </div>

        <p v-if="error" class="text-sm text-red-600">{{ error }}</p>

        <button
          type="submit"
          :disabled="loading"
          class="w-full bg-gray-900 text-white text-sm font-medium py-2 rounded-md hover:bg-gray-800 transition-colors disabled:opacity-50"
        >
          {{ loading ? 'Sending…' : 'Send sign-in link' }}
        </button>
      </form>
    </div>
  </div>
</template>
