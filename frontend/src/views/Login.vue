<template>
  <div class="login-wrap">
    <a-card class="login-card" title="SCVG-OPS 运维平台登录">
      <a-alert v-if="!hasToken" type="warning" style="margin-bottom: 16px">
        OPS 后端共享主站 JWT 鉴权，请从主站跳转或在下方粘贴主站 token。
      </a-alert>
      <a-form :model="form" @submit-success="handleLogin">
        <a-form-item label="主站 Token">
          <a-textarea
            v-model="form.token"
            :auto-size="{ minRows: 4, maxRows: 8 }"
            placeholder="eyJhbGciOi..."
            allow-clear
          />
        </a-form-item>
        <a-form-item label="CN（用户名）">
          <a-input v-model="form.cn" placeholder="例如：admin" />
        </a-form-item>
        <a-form-item label="管理员">
          <a-switch v-model="form.isAdmin" />
          <span style="margin-left: 8px; color: var(--text-muted); font-size: 12px">
            仅当 .env 中 ADMIN_CNS 包含此 CN 时生效
          </span>
        </a-form-item>
        <a-button type="primary" long html-type="submit" :loading="loading">
          进入运维平台
        </a-button>
        <a-button type="outline" status="warning" long style="margin-top: 12px" :loading="loading" @click="quickLoginSuperAdmin">
          使用测试超管身份登录
        </a-button>
      </a-form>
    </a-card>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import { Message } from '@arco-design/web-vue'

const router = useRouter()
const route = useRoute()
const auth = useAuthStore()

const hasToken = computed(() => !!route.query.token)
const loading = ref(false)

const form = ref({
  token: route.query.token || '',
  cn: route.query.cn || '',
  isAdmin: false
})

function quickLoginSuperAdmin() {
  form.value.token = 'super-admin-test-token'
  form.value.cn = 'super-admin'
  form.value.isAdmin = true
  handleLogin()
}

function handleLogin() {
  if (!form.value.token) {
    Message.warning('请输入 token')
    return
  }
  if (!form.value.cn) {
    Message.warning('请输入 cn')
    return
  }
  loading.value = true
  try {
    auth.setAuth({
      token: form.value.token,
      cn: form.value.cn,
      isAdmin: form.value.isAdmin
    })
    console.log('[Login] setAuth done, isLoggedIn:', auth.isLoggedIn)
    Message.success('登录成功')
    const redirect = route.query.redirect || '/dashboard'
    // 用 location.assign 强制整页跳转，避开 vue-router 任何潜在的响应时序问题
    setTimeout(() => {
      location.assign(redirect)
    }, 100)
  } catch (e) {
    Message.error(e.message)
    loading.value = false
  }
}
</script>

<style scoped>
.login-wrap {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, var(--bg-primary), var(--bg-secondary));
}
.login-card {
  width: 480px;
  background: var(--bg-secondary);
  border: 1px solid var(--border-subtle);
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.4);
}
:deep(.login-card .arco-card-header) {
  border-bottom: 1px solid var(--border-subtle);
}
:deep(.login-card .arco-card-header-title) {
  color: var(--accent-cyan);
}
</style>
