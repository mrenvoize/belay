import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth.js'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    // Public routes
    {
      path: '/',
      component: () => import('@/layouts/PublicLayout.vue'),
      children: [
        {
          path: '',
          name: 'enquiry-form',
          component: () => import('@/views/public/EnquiryForm.vue'),
        },
        {
          path: 'poll/:token',
          name: 'poll-response',
          component: () => import('@/views/public/PollResponse.vue'),
        },
        {
          path: 'login',
          name: 'login',
          component: () => import('@/views/auth/Login.vue'),
        },
      ],
    },

    // Admin routes
    {
      path: '/admin',
      component: () => import('@/layouts/AdminLayout.vue'),
      meta: { requiresAdmin: true },
      children: [
        {
          path: '',
          name: 'admin-dashboard',
          component: () => import('@/views/admin/Dashboard.vue'),
        },
        {
          path: 'enquiries',
          name: 'admin-enquiries',
          component: () => import('@/views/admin/EnquiryList.vue'),
        },
        {
          path: 'enquiries/:id',
          name: 'admin-enquiry-detail',
          component: () => import('@/views/admin/EnquiryDetail.vue'),
        },
        {
          path: 'instructors',
          name: 'admin-instructors',
          component: () => import('@/views/admin/InstructorList.vue'),
        },
        {
          path: 'instructors/new',
          name: 'admin-instructor-new',
          component: () => import('@/views/admin/InstructorForm.vue'),
        },
        {
          path: 'instructors/:id/edit',
          name: 'admin-instructor-edit',
          component: () => import('@/views/admin/InstructorForm.vue'),
        },
        {
          path: 'activities',
          name: 'admin-activities',
          component: () => import('@/views/admin/ActivityList.vue'),
        },
        {
          path: 'sites',
          name: 'admin-sites',
          component: () => import('@/views/admin/SiteList.vue'),
        },
        {
          path: 'settings',
          name: 'admin-settings',
          component: () => import('@/views/admin/Settings.vue'),
        },
      ],
    },

    // Instructor portal routes
    {
      path: '/instructor',
      component: () => import('@/layouts/InstructorLayout.vue'),
      meta: { requiresInstructor: true },
      children: [
        {
          path: '',
          name: 'instructor-profile',
          component: () => import('@/views/instructor/Profile.vue'),
        },
        {
          path: 'bookings',
          name: 'instructor-bookings',
          component: () => import('@/views/instructor/MyBookings.vue'),
        },
        {
          path: 'qualifications',
          name: 'instructor-qualifications',
          component: () => import('@/views/instructor/MyQualifications.vue'),
        },
        {
          path: 'polls',
          name: 'instructor-polls',
          component: () => import('@/views/instructor/MyPolls.vue'),
        },
      ],
    },
  ],
})

// Navigation guard — fetch session once, then enforce role requirements
router.beforeEach(async (to) => {
  const auth = useAuthStore()

  if (!auth.initialized) {
    await auth.fetchMe()
  }

  if (to.meta.requiresAdmin && !auth.isAdmin) {
    return { name: 'login' }
  }

  if (to.meta.requiresInstructor && !auth.isLoggedIn) {
    return { name: 'login' }
  }
})

export default router
