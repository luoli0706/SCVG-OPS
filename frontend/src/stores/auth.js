import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

// 模拟登录：OPS 后端不重复实现登录逻辑（共享主站 JWT）
// 这里仅存储 token + 解析 cn 和 is_admin
// 实际部署时用户从主站跳转携带 token 过来，OPS 验证后从 claims 解析

export const useAuthStore = defineStore('auth', () => {
  const token = ref(localStorage.getItem('ops_token') || '')
  const cn = ref(localStorage.getItem('ops_cn') || '')
  // 管理员白名单（与后端 ADMIN_CNS 对齐，简化前后端共识）
  // 实际应通过后端 /api/me 解析，或 token 携带 role claim
  const isAdmin = ref(localStorage.getItem('ops_is_admin') === '1')

  const isLoggedIn = computed(() => !!token.value)
  const isMember = computed(() => isLoggedIn.value) // 简化：有 token 即成员

  function setAuth({ token: t, cn: c, isAdmin: a = false }) {
    token.value = t
    cn.value = c
    isAdmin.value = a
    localStorage.setItem('ops_token', t)
    localStorage.setItem('ops_cn', c)
    localStorage.setItem('ops_is_admin', a ? '1' : '0')
  }

  function clear() {
    token.value = ''
    cn.value = ''
    isAdmin.value = false
    localStorage.removeItem('ops_token')
    localStorage.removeItem('ops_cn')
    localStorage.removeItem('ops_is_admin')
  }

  return {
    token, cn, isAdmin,
    isLoggedIn, isMember,
    setAuth, clear
  }
})
