import axios from 'axios'

const api = axios.create({
  baseURL: '/api'
})

let token = ''

export async function bootstrapAuth() {
  const userId = localStorage.getItem('domus.userId') || 'demo-user'
  const response = await axios.post('/api/auth/login', { userId })
  token = response.data.token
  api.defaults.headers.common.Authorization = `Bearer ${token}`
}

export default api
