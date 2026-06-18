import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '@/stores/auth'

const routes = [
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { public: true }
  },
  {
    path: '/',
    component: () => import('@/views/Layout.vue'),
    redirect: '/dashboard',
    children: [
      {
        path: 'dashboard',
        name: 'Dashboard',
        component: () => import('@/views/Dashboard.vue'),
        meta: { title: '仪表盘' }
      },
      {
        path: 'components',
        name: 'ComponentList',
        component: () => import('@/views/ComponentList.vue'),
        meta: { title: '组件列表' }
      },
      {
        path: 'components/:name/edit',
        name: 'ComponentEditor',
        component: () => import('@/views/ComponentEditor.vue'),
        meta: { title: '组件样式编辑' }
      },
      {
        path: 'knowledge',
        name: 'KnowledgeGraph',
        component: () => import('@/views/KnowledgeGraph.vue'),
        meta: { title: '知识图谱' }
      },
      {
        path: 'knowledge/:path(.*)/edit',
        name: 'KnowledgeEditor',
        component: () => import('@/views/KnowledgeEditor.vue'),
        meta: { title: '知识库编辑' }
      },
      {
        path: 'review',
        name: 'ReviewPanel',
        component: () => import('@/views/ReviewPanel.vue'),
        meta: { title: '审核面板', adminOnly: true }
      },
      {
        path: 'chat',
        name: 'OpsChat',
        component: () => import('@/views/OpsChat.vue'),
        meta: { title: '视小姬运维' }
      }
    ]
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

router.beforeEach((to, from, next) => {
  const auth = useAuthStore()
  console.log('[Guard]', to.fullPath, 'isLoggedIn:', auth.isLoggedIn, 'cn:', auth.cn, 'token:', auth.token?.slice(0, 20))
  if (to.meta.public) return next()

  if (!auth.isLoggedIn) {
    console.log('[Guard] redirect to login')
    return next({ name: 'Login', query: { redirect: to.fullPath } })
  }
  if (to.meta.adminOnly && !auth.isAdmin) {
    return next({ name: 'Dashboard' })
  }
  next()
})

export default router
