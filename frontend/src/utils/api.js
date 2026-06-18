import axios from 'axios'

// 通过 Vite 代理 /api → http://localhost:7779
const api = axios.create({
  baseURL: '/api',
  timeout: 30000
})

// 自动附加 token
api.interceptors.request.use(config => {
  const token = localStorage.getItem('ops_token')
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

// 统一错误处理
api.interceptors.response.use(
  res => res.data,
  err => {
    const message = err.response?.data?.error || err.message || '请求失败'
    if (err.response?.status === 401) {
      // 未登录时清空 token
      localStorage.removeItem('ops_token')
      if (location.pathname !== '/login') {
        location.href = '/login'
      }
    }
    return Promise.reject(new Error(message))
  }
)

export default api
