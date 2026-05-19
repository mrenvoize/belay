<script setup>
import { ref, onMounted } from 'vue'
import client from '@/api/client.js'

const loading = ref(true)
const saving = ref(false)
const saved = ref(false)
const form = ref({ auto_canvassing: false, enquiry_form_info: '', notify_on_staffable: true, notify_on_poll_expiry: true, terms_url: '' })

onMounted(async () => {
  try {
    const { data } = await client.get('/admin/settings')
    form.value.auto_canvassing = data.auto_canvassing
    form.value.enquiry_form_info = data.enquiry_form_info ?? ''
    form.value.notify_on_staffable = data.notify_on_staffable ?? true
    form.value.notify_on_poll_expiry = data.notify_on_poll_expiry ?? true
    form.value.terms_url = data.terms_url ?? ''
  } finally {
    loading.value = false
  }
})

async function save() {
  saving.value = true
  saved.value = false
  try {
    await client.put('/admin/settings', {
      auto_canvassing: form.value.auto_canvassing,
      enquiry_form_info: form.value.enquiry_form_info || null,
      notify_on_staffable: form.value.notify_on_staffable,
      notify_on_poll_expiry: form.value.notify_on_poll_expiry,
      terms_url: form.value.terms_url || null,
    })
    saved.value = true
    setTimeout(() => { saved.value = false }, 3000)
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <div class="max-w-xl">
    <h1 class="text-2xl font-semibold text-gray-900 mb-8">Settings</h1>

    <div v-if="loading" class="text-sm text-gray-400">Loading…</div>

    <form v-else class="space-y-8" @submit.prevent="save">

      <!-- Canvassing -->
      <section class="space-y-3">
        <h2 class="text-base font-semibold text-gray-900">Canvassing</h2>

        <div class="flex items-start gap-3">
          <input
            id="auto_canvassing"
            v-model="form.auto_canvassing"
            type="checkbox"
            class="mt-0.5 h-4 w-4 rounded border-gray-300 text-gray-900 focus:ring-gray-900"
          />
          <div>
            <label for="auto_canvassing" class="text-sm font-medium text-gray-700">Auto-canvassing</label>
            <p class="text-xs text-gray-500 mt-0.5">
              When enabled, instructor availability polls are sent automatically as soon as an enquiry
              is submitted with at least one activity selected. When disabled, an admin must trigger
              canvassing manually from the enquiry detail page.
            </p>
          </div>
        </div>
      </section>

      <!-- Coordinator notifications -->
      <section class="space-y-3">
        <h2 class="text-base font-semibold text-gray-900">Coordinator notifications</h2>
        <p class="text-sm text-gray-500">Email notifications sent to admin addresses configured in the server environment.</p>

        <div class="flex items-start gap-3">
          <input
            id="notify_on_staffable"
            v-model="form.notify_on_staffable"
            type="checkbox"
            class="mt-0.5 h-4 w-4 rounded border-gray-300 text-gray-900 focus:ring-gray-900"
          />
          <div>
            <label for="notify_on_staffable" class="text-sm font-medium text-gray-700">Notify when enquiry becomes staffable</label>
            <p class="text-xs text-gray-500 mt-0.5">
              Send an email to coordinators when an enquiry transitions to staffable status, ready for confirmation.
            </p>
          </div>
        </div>

        <div class="flex items-start gap-3">
          <input
            id="notify_on_poll_expiry"
            v-model="form.notify_on_poll_expiry"
            type="checkbox"
            class="mt-0.5 h-4 w-4 rounded border-gray-300 text-gray-900 focus:ring-gray-900"
          />
          <div>
            <label for="notify_on_poll_expiry" class="text-sm font-medium text-gray-700">Notify when polls expire without full cover</label>
            <p class="text-xs text-gray-500 mt-0.5">
              Send an email to coordinators when availability polls expire but an enquiry still lacks sufficient instructor coverage.
            </p>
          </div>
        </div>
      </section>

      <!-- Terms & conditions URL -->
      <section class="space-y-3">
        <h2 class="text-base font-semibold text-gray-900">Terms & conditions</h2>
        <p class="text-sm text-gray-500">
          If set, a link to your terms and conditions is shown on the public booking form with a required acceptance checkbox.
          Leave blank to hide the checkbox.
        </p>
        <input
          v-model="form.terms_url"
          type="url"
          placeholder="https://example.com/terms"
          class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900"
        />
      </section>

      <!-- Enquiry form info block -->
      <section class="space-y-3">
        <h2 class="text-base font-semibold text-gray-900">Enquiry form message</h2>
        <p class="text-sm text-gray-500">
          Optional information shown at the top of the public booking form — use this to explain
          your activities, capacity limits, typical arrangements, or anything that helps enquirers
          fill out the form correctly.
        </p>
        <textarea
          v-model="form.enquiry_form_info"
          rows="6"
          placeholder="e.g. We can accommodate groups of up to 20 participants per session. For larger groups we often recommend splitting across two evenings…"
          class="w-full px-3 py-2 border border-gray-300 rounded-md text-sm focus:outline-none focus:ring-2 focus:ring-gray-900 resize-y"
        />
      </section>

      <div class="flex items-center gap-4">
        <button
          type="submit"
          :disabled="saving"
          class="bg-gray-900 text-white text-sm font-medium px-5 py-2 rounded-md hover:bg-gray-800 transition-colors disabled:opacity-50"
        >
          {{ saving ? 'Saving…' : 'Save settings' }}
        </button>
        <span v-if="saved" class="text-sm text-green-600">Saved!</span>
      </div>
    </form>
  </div>
</template>
