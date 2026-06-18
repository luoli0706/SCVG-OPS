import { defineStore } from 'pinia'
import { ref, computed } from 'vue'

export const useAuthStore = defineStore('auth', () => {
  // 用 function 而非 const，确保 init 在 setup 函数体内每次实例化都会同步执行
  function readToken() { return localStorage.getItem('ops_token') || '' }
  function readCn() { return localStorage.getItem('ops_cn') || '' }
  function readIsAdmin() { return localStorage.getItem('ops_is_admin') === '1' }

  const token = ref(readToken())
  const cn = ref(readCn())
  const isAdmin = ref(readIsAdmin())

  const isLoggedIn = computed(() => !!token.value)
  const isMember = computed(() => isLoggedIn.value)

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

  // 兜底：监听 localStorage 变化（其他标签页 setAuth 后会同步）
  if (typeof window !== 'undefined') {
    window.addEventListener('storage', e => {
      if (e.key === 'ops_token') token.value = readToken()
      if (e.key === 'ops_cn') cn.value = readCn()
      if (e.key === 'ops_is_admin') isAdmin.value = readIsAdmin()
    })
  }

  return {
    token, cn, isAdmin,
    isLoggedIn, isMember,
    setAuth, clear
  }
})
