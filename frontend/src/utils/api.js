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
    const status = err.response?.status
    const message = err.response?.data?.error || err.message || '请求失败'

    // 仅在 401（未认证/无效 token）时跳 login，且不处于登录页
    if (status === 401 && location.pathname !== '/login') {
      localStorage.removeItem('ops_token')
      localStorage.removeItem('ops_cn')
      localStorage.removeItem('ops_is_admin')
      // 用 replace 避免在历史栈里堆积
      location.replace('/login')
    }
    return Promise.reject(new Error(message))
  }
)

export default api
