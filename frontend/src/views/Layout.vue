<template>
  <a-layout class="ops-layout">
    <a-layout-sider
      :width="220"
      :collapsed="collapsed"
      collapsible
      theme="dark"
      breakpoint="md"
    >
      <div class="logo">
        <span class="logo-mark">⚙</span>
        <span v-if="!collapsed" class="logo-text">SCVG-OPS</span>
      </div>
      <a-menu
        :selected-keys="[$route.path]"
        theme="dark"
        @menu-item-click="goTo"
      >
        <a-menu-item key="/dashboard">
          <template #icon><icon-dashboard /></template>
          仪表盘
        </a-menu-item>
        <a-menu-item key="/components">
          <template #icon><icon-code /></template>
          组件样式
        </a-menu-item>
        <a-menu-item key="/knowledge">
          <template #icon><icon-book /></template>
          知识图谱
        </a-menu-item>
        <a-menu-item key="/chat">
          <template #icon><icon-robot /></template>
          视小姬运维
        </a-menu-item>
        <a-menu-item v-if="auth.isAdmin" key="/review">
          <template #icon><icon-check-circle /></template>
          审核面板
        </a-menu-item>
      </a-menu>
    </a-layout-sider>

    <a-layout>
      <a-layout-header class="ops-header">
        <div class="header-left">
          <a-button
            shape="circle"
            size="small"
            @click="collapsed = !collapsed"
          >
            <template #icon><icon-menu /></template>
          </a-button>
          <span class="page-title">{{ $route.meta.title || '' }}</span>
        </div>
        <div class="header-right">
          <span class="user-cn">{{ auth.cn }}</span>
          <a-tag v-if="auth.isAdmin" color="orange" size="small">管理员</a-tag>
          <a-button size="mini" @click="logout">退出</a-button>
        </div>
      </a-layout-header>

      <a-layout-content class="ops-content">
        <router-view />
      </a-layout-content>
    </a-layout>
  </a-layout>
</template>

<script setup>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '@/stores/auth'
import {
  IconDashboard, IconCode, IconBook, IconRobot,
  IconCheckCircle, IconMenu
} from '@arco-design/web-vue/es/icon'

const router = useRouter()
const auth = useAuthStore()
const collapsed = ref(false)

function goTo(key) {
  router.push(key)
}

function logout() {
  auth.clear()
  router.push('/login')
}
</script>

<style scoped>
.ops-layout {
  height: 100vh;
}

.logo {
  height: 60px;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 0 20px;
  border-bottom: 1px solid var(--border-subtle);
  color: var(--accent-cyan);
  font-weight: 600;
  font-size: 16px;
  letter-spacing: 0.5px;
}
.logo-mark { font-size: 22px; }
.logo-text { color: var(--text-primary); }

.ops-header {
  background: var(--bg-secondary);
  border-bottom: 1px solid var(--border-subtle);
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 0 24px;
  height: 56px;
}
.header-left { display: flex; align-items: center; gap: 16px; }
.page-title { font-size: 15px; color: var(--text-secondary); }
.header-right { display: flex; align-items: center; gap: 12px; }
.user-cn {
  font-family: var(--font-mono);
  color: var(--accent-cyan);
  font-size: 13px;
}

.ops-content {
  background: var(--bg-primary);
  padding: 24px;
  overflow: auto;
}
</style>
