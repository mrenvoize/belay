import axios from 'axios'
import router from '@/router/index.js'

const client = axios.create({
  baseURL: '/api',
  withCredentials: true,
  headers: { 'Content-Type': 'application/json' },
})

client.interceptors.response.use(
  response => response,
  error => {
    // Don't redirect on /auth/me 401 — that's the session probe on page load,
    // and unauthenticated users should be able to reach public routes.
    if (error.response?.status === 401 && error.config.url !== '/auth/me') {
      router.push({ name: 'login' })
    }
    return Promise.reject(error)
  },
)

export default client
