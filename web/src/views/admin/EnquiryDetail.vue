<script setup>
import { ref, onMounted, computed, watch } from 'vue'
import { useRoute } from 'vue-router'
import client from '@/api/client.js'
import { formatDate, formatTime } from '@/utils/date.js'

const route = useRoute()
const enquiry = ref(null)
const loading = ref(true)
const actionLoading = ref(false)
const error = ref('')

// Activity slot management
const allActivities = ref([])
const addingSlot = ref(false)
const newSlot = ref({ activity_id: '', participant_count: 0 })
const slotSaving = ref(false)
const editingSlot = ref(null)
const editSlot = ref({})
const editMessage = ref('')
const editSlotError = ref('')

// Auto-fill end time to start + 90 minutes when start changes and end is empty.
watch(() => editSlot.value.start_time, (startStr) => {
  if (!startStr || editSlot.value.end_time) return
  const start = new Date(startStr)
  if (isNaN(start.getTime())) return
  const end = new Date(start.getTime() + 90 * 60 * 1000)
  const pad = n => String(n).padStart(2, '0')
  editSlot.value.end_time = `${end.getFullYear()}-${pad(end.getMonth() + 1)}-${pad(end.getDate())}T${pad(end.getHours())}:${pad(end.getMinutes())}`
})

// Assignment management
const allInstructors = ref([])
const addingAssignment = ref(false)
const newAssignment = ref({ enquiry_activity_id: '', instructor_id: '', role: 'lead' })
const assignmentSaving = ref(false)
const editingAssignment = ref(null)
const editAssignmentRole = ref('')

const ROLES = ['lead', 'assistant', 'dual_supervisor']

const roleLabel = {
  lead: 'Lead',
  assistant: 'Assistant',
  dual_supervisor: 'Dual Supervisor',
}

async function loadEnquiry() {
  const { data } = await client.get(`/admin/enquiries/${route.params.id}`)
  enquiry.value = data
  if (newSlot.value.participant_count === 0) {
    newSlot.value.participant_count = data.participant_count
  }
}

onMounted(async () => {
  try {
    const [, activitiesRes, instructorsRes] = await Promise.all([
      loadEnquiry(),
      client.get('/admin/activities'),
      client.get('/admin/instructors'),
    ])
    allActivities.value = activitiesRes.data ?? []
    allInstructors.value = instructorsRes.data ?? []
  } catch {
    error.value = 'Failed to load enquiry.'
  } finally {
    loading.value = false
  }
})

async function addSlot() {
  if (!newSlot.value.activity_id) return
  slotSaving.value = true
  try {
    await client.post(`/admin/enquiries/${route.params.id}/activities`, newSlot.value)
    await loadEnquiry()
    newSlot.value = { activity_id: '', participant_count: enquiry.value.participant_count }
    addingSlot.value = false
  } finally {
    slotSaving.value = false
  }
}

function startEditSlot(slot) {
  editingSlot.value = slot.id
  editSlot.value = {
    participant_count: slot.participant_count,
    site_id: slot.site_id ?? '',
    start_time: slot.start_time ? slot.start_time.slice(0, 16) : '',
    end_time: slot.end_time ? slot.end_time.slice(0, 16) : '',
  }
  editMessage.value = ''
}

async function saveEditSlot(slotId) {
  editSlotError.value = ''
  if (editSlot.value.start_time && editSlot.value.end_time &&
      editSlot.value.end_time <= editSlot.value.start_time) {
    editSlotError.value = 'End time must be after start time.'
    return
  }
  slotSaving.value = true
  try {
    const payload = { ...editSlot.value }
    if (editMessage.value) payload.message = editMessage.value
    if (!payload.site_id) delete payload.site_id
    if (!payload.start_time) delete payload.start_time
    if (!payload.end_time) delete payload.end_time
    await client.put(`/admin/enquiries/${route.params.id}/activities/${slotId}`, payload)
    await loadEnquiry()
    editingSlot.value = null
  } finally {
    slotSaving.value = false
  }
}

async function deleteSlot(slotId) {
  if (!window.confirm('Remove this activity slot?')) return
  await client.delete(`/admin/enquiries/${route.params.id}/activities/${slotId}`)
  await loadEnquiry()
}

async function canvass() {
  actionLoading.value = true
  try {
    const { data } = await client.post(`/admin/enquiries/${route.params.id}/canvass`)
    enquiry.value = data
  } finally {
    actionLoading.value = false
  }
}

async function confirm() {
  actionLoading.value = true
  try {
    const { data } = await client.post(`/admin/enquiries/${route.params.id}/confirm`)
    enquiry.value = data
  } finally {
    actionLoading.value = false
  }
}

async function decline() {
  if (!window.confirm('Decline this enquiry?')) return
  actionLoading.value = true
  try {
    const { data } = await client.post(`/admin/enquiries/${route.params.id}/decline`)
    enquiry.value = data
  } finally {
    actionLoading.value = false
  }
}

async function cancelBooking() {
  if (!window.confirm('Cancel this booking? The enquirer will be notified by email.')) return
  actionLoading.value = true
  try {
    const { data } = await client.post(`/admin/enquiries/${route.params.id}/cancel`)
    enquiry.value = data
  } finally {
    actionLoading.value = false
  }
}

const chasingPoll = ref(null)

async function chasePoll(pollId) {
  chasingPoll.value = pollId
  try {
    await client.post(`/admin/enquiries/${route.params.id}/polls/${pollId}/chase`)
  } finally {
    chasingPoll.value = null
  }
}

const editingPoll = ref(null)
const editPollResponse = ref('')
const editPollNotes = ref('')
const pollSaving = ref(false)

function startEditPoll(poll) {
  editingPoll.value = poll.id
  editPollResponse.value = poll.response?.response ?? ''
  editPollNotes.value = poll.response?.notes ?? ''
}

async function saveEditPoll(pollId) {
  if (!editPollResponse.value) return
  pollSaving.value = true
  try {
    await client.put(`/admin/enquiries/${route.params.id}/polls/${pollId}/response`, {
      response: editPollResponse.value,
      notes: editPollNotes.value || null,
    })
    await loadEnquiry()
    editingPoll.value = null
  } finally {
    pollSaving.value = false
  }
}

async function addAssignment() {
  if (!newAssignment.value.enquiry_activity_id || !newAssignment.value.instructor_id) return
  assignmentSaving.value = true
  try {
    await client.post(`/admin/enquiries/${route.params.id}/assignments`, newAssignment.value)
    await loadEnquiry()
    newAssignment.value = { enquiry_activity_id: '', instructor_id: '', role: 'lead' }
    addingAssignment.value = false
  } finally {
    assignmentSaving.value = false
  }
}

function startEditAssignment(a) {
  editingAssignment.value = a.id
  editAssignmentRole.value = a.role
}

async function saveEditAssignment(assignmentId) {
  assignmentSaving.value = true
  try {
    await client.put(`/admin/enquiries/${route.params.id}/assignments/${assignmentId}`, { role: editAssignmentRole.value })
    await loadEnquiry()
    editingAssignment.value = null
  } finally {
    assignmentSaving.value = false
  }
}

async function removeAssignment(assignmentId) {
  if (!window.confirm('Remove this assignment?')) return
  await client.delete(`/admin/enquiries/${route.params.id}/assignments/${assignmentId}`)
  await loadEnquiry()
}

const slotName = computed(() => {
  const map = {}
  for (const slot of (enquiry.value?.activities ?? [])) {
    map[slot.id] = slot.activity_name + (slot.start_time ? ` · ${formatTime(slot.start_time)}` : '')
  }
  return map
})

const responseCount = computed(() =>
  enquiry.value?.polls?.filter(p => p.status === 'responded').length ?? 0
)
const availableCount = computed(() =>
  enquiry.value?.polls?.filter(p => p.response?.response === 'available').length ?? 0
)

const statusColour = {
  new:        'bg-gray-100 text-gray-700',
  canvassing: 'bg-blue-100 text-blue-700',
  staffable:  'bg-green-100 text-green-700',
  confirmed:  'bg-emerald-100 text-emerald-700',
  declined:   'bg-red-100 text-red-700',
  cancelled:  'bg-gray-100 text-gray-500',
}

const pollStatusColour = {
  pending:   'text-gray-400',
  sent:      'text-blue-600',
  responded: 'text-green-600',
  expired:   'text-red-400',
}
</script>

<template>
  <div>
    <div v-if="loading" class="text-sm text-gray-400">Loading…</div>
    <div v-else-if="error" class="text-sm text-red-600">{{ error }}</div>

    <template v-else-if="enquiry">
      <!-- Header -->
      <div class="flex items-start justify-between mb-8">
        <div>
          <h1 class="text-2xl font-semibold text-gray-900">{{ enquiry.group_name }}</h1>
          <p class="text-sm text-gray-500 mt-1">
            {{ formatDate(enquiry.requested_date) }}
            <span v-if="enquiry.preferred_time"> at {{ enquiry.preferred_time }}</span>
            <span v-if="enquiry.date_flexible" class="ml-1 text-xs text-amber-600">(flexible)</span>
            · {{ enquiry.participant_count }} participants
            <span v-if="enquiry.section" class="ml-1 text-xs font-medium text-gray-600">· {{ enquiry.section }}</span>
          </p>
        </div>
        <span :class="['text-sm font-medium px-3 py-1 rounded-full', statusColour[enquiry.status]]">
          {{ enquiry.status }}
        </span>
      </div>

      <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
        <!-- Left column -->
        <div class="lg:col-span-2 space-y-6">

          <!-- Contact -->
          <section class="bg-white border border-gray-200 rounded-lg p-5">
            <h2 class="text-sm font-semibold text-gray-900 mb-3">Contact</h2>
            <dl class="grid grid-cols-2 gap-2 text-sm">
              <dt class="text-gray-500">Name</dt><dd>{{ enquiry.contact_name }}</dd>
              <dt class="text-gray-500">Email</dt><dd>{{ enquiry.contact_email }}</dd>
              <dt class="text-gray-500">Phone</dt><dd>{{ enquiry.contact_phone || '—' }}</dd>
            </dl>
          </section>

          <!-- Activity slots -->
          <section class="bg-white border border-gray-200 rounded-lg p-5">
            <div class="flex items-center justify-between mb-3">
              <h2 class="text-sm font-semibold text-gray-900">Activity slots</h2>
              <button
                v-if="!addingSlot"
                class="text-xs text-blue-600 hover:text-blue-800"
                @click="addingSlot = true"
              >
                + Add slot
              </button>
            </div>

            <!-- Existing slots -->
            <div v-if="enquiry.activities?.length" class="space-y-3 mb-3">
              <div
                v-for="slot in enquiry.activities"
                :key="slot.id"
                class="border border-gray-100 rounded-lg"
              >
                <!-- View -->
                <div v-if="editingSlot !== slot.id" class="flex items-start justify-between p-3 text-sm">
                  <div>
                    <p class="font-medium text-gray-900">{{ slot.activity_name }}</p>
                    <p class="text-xs text-gray-500 mt-0.5">
                      <span v-if="slot.site_name">{{ slot.site_name }} · </span>
                      <span v-if="slot.start_time">{{ formatTime(slot.start_time) }} – {{ formatTime(slot.end_time) }} · </span>
                      {{ slot.participant_count }} participants
                    </p>
                  </div>
                  <div class="flex gap-3 ml-4 shrink-0">
                    <button class="text-xs text-blue-600 hover:text-blue-800" @click="startEditSlot(slot)">Edit</button>
                    <button class="text-xs text-red-500 hover:text-red-700" @click="deleteSlot(slot.id)">Remove</button>
                  </div>
                </div>

                <!-- Edit -->
                <div v-else class="p-3 space-y-3 text-sm">
                  <p class="font-medium text-gray-700">{{ slot.activity_name }}</p>
                  <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                    <div>
                      <label class="block text-xs font-medium text-gray-600 mb-1">Participants</label>
                      <input v-model.number="editSlot.participant_count" type="number" min="1"
                        class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
                    </div>
                    <div>
                      <label class="block text-xs font-medium text-gray-600 mb-1">Start time</label>
                      <input v-model="editSlot.start_time" type="datetime-local"
                        class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
                    </div>
                    <div>
                      <label class="block text-xs font-medium text-gray-600 mb-1">End time</label>
                      <input v-model="editSlot.end_time" type="datetime-local"
                        class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
                    </div>
                  </div>
                  <div>
                    <label class="block text-xs font-medium text-gray-600 mb-1">
                      Message to enquiree <span class="text-gray-400">(optional — leave blank to update silently)</span>
                    </label>
                    <textarea v-model="editMessage" rows="2" placeholder="e.g. We've updated your session to start at 10:00…"
                      class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900 resize-none" />
                  </div>
                  <p v-if="editSlotError" class="text-xs text-red-600">{{ editSlotError }}</p>
                  <div class="flex gap-2">
                    <button :disabled="slotSaving"
                      class="bg-gray-900 text-white text-xs font-medium px-3 py-1.5 rounded hover:bg-gray-800 disabled:opacity-50"
                      @click="saveEditSlot(slot.id)">
                      {{ slotSaving ? 'Saving…' : 'Save' }}
                    </button>
                    <button class="text-xs text-gray-500 hover:text-gray-900 py-1.5" @click="editingSlot = null; editSlotError = ''">Cancel</button>
                  </div>
                </div>
              </div>
            </div>
            <p v-else-if="!addingSlot" class="text-sm text-gray-400 mb-3">No activity slots yet.</p>

            <!-- Add slot form -->
            <div v-if="addingSlot" class="border border-dashed border-gray-300 rounded-lg p-3 space-y-3 text-sm">
              <p class="text-xs font-semibold text-gray-600 uppercase tracking-wide">New slot</p>
              <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
                <div>
                  <label class="block text-xs font-medium text-gray-600 mb-1">Activity</label>
                  <select v-model="newSlot.activity_id"
                    class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900">
                    <option value="">Select…</option>
                    <option v-for="a in allActivities" :key="a.id" :value="a.id">{{ a.name }}</option>
                  </select>
                </div>
                <div>
                  <label class="block text-xs font-medium text-gray-600 mb-1">Participants</label>
                  <input v-model.number="newSlot.participant_count" type="number" min="1"
                    class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
                </div>
              </div>
              <div class="flex gap-2">
                <button :disabled="!newSlot.activity_id || slotSaving"
                  class="bg-gray-900 text-white text-xs font-medium px-3 py-1.5 rounded hover:bg-gray-800 disabled:opacity-50"
                  @click="addSlot">
                  {{ slotSaving ? 'Saving…' : 'Add slot' }}
                </button>
                <button class="text-xs text-gray-500 hover:text-gray-900 py-1.5" @click="addingSlot = false">Cancel</button>
              </div>
            </div>
          </section>

          <!-- Polls / responses -->
          <section v-if="enquiry.polls?.length" class="bg-white border border-gray-200 rounded-lg p-5">
            <div class="flex items-center justify-between mb-3">
              <h2 class="text-sm font-semibold text-gray-900">Instructor polls</h2>
              <span class="text-xs text-gray-500">
                {{ responseCount }} / {{ enquiry.polls.length }} responded · {{ availableCount }} available
              </span>
            </div>
            <table class="w-full text-sm">
              <thead>
                <tr class="text-left text-xs text-gray-400 border-b border-gray-100">
                  <th class="pb-2 font-normal">Instructor</th>
                  <th class="pb-2 font-normal">Channel</th>
                  <th class="pb-2 font-normal">Status</th>
                  <th class="pb-2 font-normal">Response</th>
                  <th class="pb-2 font-normal">Notes</th>
                  <th class="pb-2 font-normal"></th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-50">
                <template v-for="poll in enquiry.polls" :key="poll.id">
                  <tr>
                    <td class="py-2 text-gray-900">{{ poll.instructor_name }}</td>
                    <td class="py-2 text-gray-500 capitalize">{{ poll.channel }}</td>
                    <td class="py-2">
                      <span :class="['font-medium capitalize', pollStatusColour[poll.status]]">
                        {{ poll.status }}
                      </span>
                    </td>
                    <td class="py-2 text-gray-600 capitalize">
                      {{ poll.response?.response || '—' }}
                    </td>
                    <td class="py-2 text-gray-500 text-xs max-w-[180px] truncate" :title="poll.response?.notes">
                      {{ poll.response?.notes || '' }}
                    </td>
                    <td class="py-2 text-right whitespace-nowrap">
                      <button
                        v-if="poll.status !== 'responded' && poll.status !== 'expired' && editingPoll !== poll.id"
                        :disabled="chasingPoll === poll.id"
                        class="text-xs text-amber-600 hover:text-amber-800 disabled:opacity-50 mr-3"
                        @click="chasePoll(poll.id)"
                      >
                        {{ chasingPoll === poll.id ? 'Sending…' : 'Chase' }}
                      </button>
                      <button
                        v-if="editingPoll !== poll.id"
                        class="text-xs text-blue-600 hover:text-blue-800"
                        @click="startEditPoll(poll)"
                      >
                        Edit
                      </button>
                      <template v-else>
                        <button
                          :disabled="pollSaving || !editPollResponse"
                          class="text-xs text-green-600 hover:text-green-800 mr-2 disabled:opacity-50"
                          @click="saveEditPoll(poll.id)"
                        >
                          {{ pollSaving ? 'Saving…' : 'Save' }}
                        </button>
                        <button class="text-xs text-gray-500 hover:text-gray-900" @click="editingPoll = null">Cancel</button>
                      </template>
                    </td>
                  </tr>
                  <tr v-if="editingPoll === poll.id">
                    <td colspan="6" class="pb-3 pt-1">
                      <div class="flex items-center gap-3">
                        <select v-model="editPollResponse"
                          class="px-2 py-1 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900">
                          <option value="">— select response —</option>
                          <option value="available">Available</option>
                          <option value="maybe">Maybe</option>
                          <option value="unavailable">Unavailable</option>
                        </select>
                        <input v-model="editPollNotes" type="text" placeholder="Notes (optional)"
                          class="flex-1 px-2 py-1 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900" />
                      </div>
                    </td>
                  </tr>
                </template>
              </tbody>
            </table>
          </section>

          <!-- Booking assignments (confirmed enquiries) -->
          <section v-if="enquiry.status === 'confirmed'" class="bg-white border border-gray-200 rounded-lg p-5">
            <div class="flex items-center justify-between mb-3">
              <h2 class="text-sm font-semibold text-gray-900">Assigned instructors</h2>
              <button
                v-if="!addingAssignment"
                class="text-xs text-blue-600 hover:text-blue-800"
                @click="addingAssignment = true"
              >
                + Add
              </button>
            </div>

            <table v-if="enquiry.assignments?.length" class="w-full text-sm mb-3">
              <thead>
                <tr class="text-left text-xs text-gray-400 border-b border-gray-100">
                  <th class="pb-2 font-normal">Instructor</th>
                  <th class="pb-2 font-normal">Activity slot</th>
                  <th class="pb-2 font-normal">Role</th>
                  <th class="pb-2 font-normal"></th>
                </tr>
              </thead>
              <tbody class="divide-y divide-gray-50">
                <tr v-for="a in enquiry.assignments" :key="a.id">
                  <td class="py-2 text-gray-900">{{ a.instructor_name }}</td>
                  <td class="py-2 text-gray-500 text-xs">{{ slotName[a.enquiry_activity_id] ?? '—' }}</td>
                  <td class="py-2">
                    <span v-if="editingAssignment !== a.id" class="text-gray-600">{{ roleLabel[a.role] ?? a.role }}</span>
                    <select v-else v-model="editAssignmentRole"
                      class="px-2 py-1 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900">
                      <option v-for="r in ROLES" :key="r" :value="r">{{ roleLabel[r] ?? r }}</option>
                    </select>
                  </td>
                  <td class="py-2 text-right whitespace-nowrap">
                    <template v-if="editingAssignment !== a.id">
                      <button class="text-xs text-blue-600 hover:text-blue-800 mr-3" @click="startEditAssignment(a)">Edit</button>
                      <button class="text-xs text-red-500 hover:text-red-700" @click="removeAssignment(a.id)">Remove</button>
                    </template>
                    <template v-else>
                      <button :disabled="assignmentSaving"
                        class="text-xs text-green-600 hover:text-green-800 mr-3 disabled:opacity-50"
                        @click="saveEditAssignment(a.id)">
                        {{ assignmentSaving ? 'Saving…' : 'Save' }}
                      </button>
                      <button class="text-xs text-gray-500 hover:text-gray-900" @click="editingAssignment = null">Cancel</button>
                    </template>
                  </td>
                </tr>
              </tbody>
            </table>
            <p v-else-if="!addingAssignment" class="text-sm text-gray-400 mb-3">No instructors assigned yet.</p>

            <!-- Add assignment form -->
            <div v-if="addingAssignment" class="border border-dashed border-gray-300 rounded-lg p-3 space-y-3 text-sm">
              <p class="text-xs font-semibold text-gray-600 uppercase tracking-wide">New assignment</p>
              <div class="grid grid-cols-1 sm:grid-cols-3 gap-3">
                <div>
                  <label class="block text-xs font-medium text-gray-600 mb-1">Activity slot</label>
                  <select v-model="newAssignment.enquiry_activity_id"
                    class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900">
                    <option value="">Select…</option>
                    <option v-for="slot in enquiry.activities" :key="slot.id" :value="slot.id">
                      {{ slot.activity_name }}{{ slot.start_time ? ' · ' + formatTime(slot.start_time) : '' }}
                    </option>
                  </select>
                </div>
                <div>
                  <label class="block text-xs font-medium text-gray-600 mb-1">Instructor</label>
                  <select v-model="newAssignment.instructor_id"
                    class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900">
                    <option value="">Select…</option>
                    <option v-for="i in allInstructors" :key="i.id" :value="i.id">{{ i.name }}</option>
                  </select>
                </div>
                <div>
                  <label class="block text-xs font-medium text-gray-600 mb-1">Role</label>
                  <select v-model="newAssignment.role"
                    class="w-full px-3 py-1.5 border border-gray-300 rounded text-sm focus:outline-none focus:ring-2 focus:ring-gray-900">
                    <option v-for="r in ROLES" :key="r" :value="r">{{ roleLabel[r] ?? r }}</option>
                  </select>
                </div>
              </div>
              <div class="flex gap-2">
                <button
                  :disabled="!newAssignment.enquiry_activity_id || !newAssignment.instructor_id || assignmentSaving"
                  class="bg-gray-900 text-white text-xs font-medium px-3 py-1.5 rounded hover:bg-gray-800 disabled:opacity-50"
                  @click="addAssignment">
                  {{ assignmentSaving ? 'Saving…' : 'Add' }}
                </button>
                <button class="text-xs text-gray-500 hover:text-gray-900 py-1.5" @click="addingAssignment = false">Cancel</button>
              </div>
            </div>
          </section>

          <!-- Notes -->
          <section v-if="enquiry.notes" class="bg-white border border-gray-200 rounded-lg p-5">
            <h2 class="text-sm font-semibold text-gray-900 mb-2">Notes</h2>
            <p class="text-sm text-gray-700 whitespace-pre-wrap">{{ enquiry.notes }}</p>
          </section>
        </div>

        <!-- Right column: actions -->
        <div class="space-y-3">
          <div class="bg-white border border-gray-200 rounded-lg p-5 space-y-3">
            <h2 class="text-sm font-semibold text-gray-900">Actions</h2>

            <button
              v-if="enquiry.status === 'new'"
              :disabled="actionLoading"
              class="w-full bg-blue-600 text-white text-sm font-medium py-2 rounded-md hover:bg-blue-700 transition-colors disabled:opacity-50"
              @click="canvass"
            >
              Start canvassing
            </button>

            <button
              v-if="enquiry.status === 'staffable'"
              :disabled="actionLoading"
              class="w-full bg-green-600 text-white text-sm font-medium py-2 rounded-md hover:bg-green-700 transition-colors disabled:opacity-50"
              @click="confirm"
            >
              Confirm booking
            </button>

            <button
              v-if="['new', 'canvassing', 'staffable'].includes(enquiry.status)"
              :disabled="actionLoading"
              class="w-full bg-white text-red-600 border border-red-200 text-sm font-medium py-2 rounded-md hover:bg-red-50 transition-colors disabled:opacity-50"
              @click="decline"
            >
              Decline enquiry
            </button>

            <button
              v-if="enquiry.status === 'confirmed'"
              :disabled="actionLoading"
              class="w-full bg-white text-red-600 border border-red-200 text-sm font-medium py-2 rounded-md hover:bg-red-50 transition-colors disabled:opacity-50"
              @click="cancelBooking"
            >
              Cancel booking
            </button>

            <p v-if="enquiry.status === 'canvassing'" class="text-xs text-gray-500">
              Polls have been sent. Waiting for responses before the enquiry can be confirmed.
            </p>
            <p v-if="enquiry.status === 'confirmed'" class="text-xs text-gray-500">
              This booking is confirmed.
            </p>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>
