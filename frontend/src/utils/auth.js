// AI 工具专用客户端（用 API Key 而非 JWT）
// 仅给视小姬 OPS 工具页面的"测试通道"使用

import axios from 'axios'

const aiApi = axios.create({
  baseURL: '/api/ai/tools',
  timeout: 30000
})

aiApi.interceptors.request.use(config => {
  const key = localStorage.getItem('ops_api_key') || 'ops-ai-api-key-change-me'
  config.headers['X-OPS-API-Key'] = key
  return config
})

aiApi.interceptors.response.use(
  res => res.data,
  err => Promise.reject(new Error(err.response?.data?.error || err.message))
)

export default aiApi
