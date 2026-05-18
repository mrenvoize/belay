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
    if (error.response?.status === 401) {
      router.push({ name: 'login' })
    }
    return Promise.reject(error)
  },
)

export default client
