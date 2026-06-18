<template>
  <div class="dashboard">
    <a-row :gutter="16">
      <a-col :span="6">
        <a-card class="stat-card">
          <div class="stat-label">主站组件</div>
          <div class="stat-value">{{ stats.components }}</div>
          <div class="stat-sub">可编辑样式</div>
        </a-card>
      </a-col>
      <a-col :span="6">
        <a-card class="stat-card">
          <div class="stat-label">知识库节点</div>
          <div class="stat-value">{{ stats.kbNodes }}</div>
          <div class="stat-sub">Markdown 文档</div>
        </a-card>
      </a-col>
      <a-col :span="6">
        <a-card class="stat-card">
          <div class="stat-label">待审核</div>
          <div class="stat-value" :class="{ alert: stats.pendingReview > 0 }">
            {{ stats.pendingReview }}
          </div>
          <div class="stat-sub">需处理变更</div>
        </a-card>
      </a-col>
      <a-col :span="6">
        <a-card class="stat-card">
          <div class="stat-label">我的草稿</div>
          <div class="stat-value">{{ stats.myDrafts }}</div>
          <div class="stat-sub">未提交</div>
        </a-card>
      </a-col>
    </a-row>

    <a-row :gutter="16" style="margin-top: 16px">
      <a-col :span="14">
        <a-card title="快速入口">
          <a-space wrap>
            <a-button type="primary" @click="$router.push('/components')">
              <template #icon><icon-code /></template>
              浏览组件
            </a-button>
            <a-button @click="$router.push('/knowledge')">
              <template #icon><icon-book /></template>
              知识图谱
            </a-button>
            <a-button @click="$router.push('/chat')">
              <template #icon><icon-robot /></template>
              视小姬运维
            </a-button>
            <a-button v-if="auth.isAdmin" status="warning" @click="$router.push('/review')">
              <template #icon><icon-check-circle /></template>
              审核面板
            </a-button>
          </a-space>
        </a-card>
      </a-col>
      <a-col :span="10">
        <a-card title="系统信息">
          <a-descriptions :column="1" size="small">
            <a-descriptions-item label="当前用户">
              <span class="mono">{{ auth.cn }}</span>
              <a-tag v-if="auth.isAdmin" color="orange" size="small" style="margin-left:8px">管理员</a-tag>
            </a-descriptions-item>
            <a-descriptions-item label="OPS 后端">http://localhost:7779</a-descriptions-item>
            <a-descriptions-item label="主站前端">../SeventhCenturyVideoGroup/frontend</a-descriptions-item>
            <a-descriptions-item label="知识库">../SeventhCenturyVideoGroup/backend/AI-data-source</a-descriptions-item>
          </a-descriptions>
        </a-card>
      </a-col>
    </a-row>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import api from '@/utils/api'
import { useAuthStore } from '@/stores/auth'
import { Message } from '@arco-design/web-vue'

const auth = useAuthStore()
const stats = ref({
  components: '-',
  kbNodes: '-',
  pendingReview: '-',
  myDrafts: '-'
})

onMounted(async () => {
  // 用 Promise.allSettled 避免任一失败影响其他
  const safeGet = p => p.then(r => r).catch(e => null)

  const [comps, tree, pending, drafts] = await Promise.allSettled([
    safeGet(api.get('/components')),
    safeGet(api.get('/kb/tree')),
    safeGet(api.get('/changes?status=pending_review')),
    safeGet(api.get('/changes?status=draft&author=' + encodeURIComponent(auth.cn)))
  ])

  if (comps.status === 'fulfilled' && comps.value) {
    stats.value.components = comps.value.components?.length ?? 0
  }
  if (tree.status === 'fulfilled' && tree.value) {
    function count(nodes) {
      let n = 0
      for (const node of nodes || []) {
        if (node.isDir) n += count(node.children)
        else n++
      }
      return n
    }
    stats.value.kbNodes = count(tree.value)
  }
  if (pending.status === 'fulfilled' && pending.value) {
    stats.value.pendingReview = pending.value.changes?.length ?? 0
  }
  if (drafts.status === 'fulfilled' && drafts.value) {
    stats.value.myDrafts = drafts.value.changes?.length ?? 0
  }
})
</script>

<style scoped>
.dashboard { max-width: 1400px; }
.stat-card {
  background: var(--bg-secondary);
  border: 1px solid var(--border-subtle);
}
.stat-label {
  color: var(--text-muted);
  font-size: 12px;
  text-transform: uppercase;
  letter-spacing: 0.5px;
}
.stat-value {
  font-size: 32px;
  font-weight: 600;
  color: var(--accent-cyan);
  margin: 8px 0 4px;
  font-family: var(--font-mono);
}
.stat-value.alert { color: var(--accent-amber); }
.stat-sub { color: var(--text-muted); font-size: 12px; }
.mono { font-family: var(--font-mono); }
</style>
