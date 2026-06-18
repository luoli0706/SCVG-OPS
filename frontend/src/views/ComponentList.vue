<template>
  <div class="comp-list">
    <a-card>
      <template #title>
        <span>主站组件</span>
        <a-tag style="margin-left: 8px">{{ filtered.length }} 个</a-tag>
      </template>
      <template #extra>
        <a-input-search
          v-model="keyword"
          placeholder="搜索组件名..."
          style="width: 240px"
          allow-clear
        />
      </template>

      <a-spin :loading="loading" tip="扫描中...">
        <a-empty v-if="!loading && filtered.length === 0" description="无匹配组件" />
        <a-grid v-else :cols="4" :col-gap="12" :row-gap="12">
          <a-grid-item v-for="c in filtered" :key="c.path">
            <div class="comp-card" @click="open(c)">
              <div class="comp-icon">
                <icon-code v-if="c.category === 'component'" />
                <icon-file v-else />
              </div>
              <div class="comp-name">{{ c.name }}</div>
              <div class="comp-path">{{ c.path }}</div>
              <a-tag size="small" :color="c.category === 'view' ? 'arcoblue' : 'gray'">
                {{ c.category }}
              </a-tag>
            </div>
          </a-grid-item>
        </a-grid>
      </a-spin>
    </a-card>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import api from '@/utils/api'
import { Message } from '@arco-design/web-vue'
import { IconCode, IconFile } from '@arco-design/web-vue/es/icon'

const router = useRouter()
const components = ref([])
const loading = ref(false)
const keyword = ref('')

const filtered = computed(() => {
  const k = keyword.value.trim().toLowerCase()
  if (!k) return components.value
  return components.value.filter(c => c.name.toLowerCase().includes(k))
})

async function load() {
  loading.value = true
  try {
    const res = await api.get('/components')
    components.value = res.components || []
  } catch (e) {
    Message.error('加载失败: ' + e.message)
  } finally {
    loading.value = false
  }
}

function open(c) {
  router.push({ name: 'ComponentEditor', params: { name: c.name } })
}

onMounted(load)
</script>

<style scoped>
.comp-card {
  background: var(--bg-elevated);
  border: 1px solid var(--border-subtle);
  border-radius: 6px;
  padding: 16px;
  cursor: pointer;
  transition: all 0.2s ease;
  height: 100%;
}
.comp-card:hover {
  border-color: var(--accent-cyan);
  background: rgba(15, 155, 142, 0.06);
  transform: translateY(-2px);
}
.comp-icon {
  font-size: 20px;
  color: var(--accent-cyan);
  margin-bottom: 8px;
}
.comp-name {
  font-weight: 600;
  color: var(--text-primary);
  font-family: var(--font-mono);
  font-size: 14px;
}
.comp-path {
  font-family: var(--font-mono);
  font-size: 11px;
  color: var(--text-muted);
  margin: 4px 0 8px;
  word-break: break-all;
}
</style>
