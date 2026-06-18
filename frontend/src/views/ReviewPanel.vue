<template>
  <div class="review">
    <a-row :gutter="12">
      <a-col :span="10">
        <a-card title="待处理变更" class="list-pane">
          <template #extra>
            <a-select
              v-model="filter"
              size="small"
              style="width: 140px"
              @change="load"
            >
              <a-option value="pending_review">待审核</a-option>
              <a-option value="approved">已批准</a-option>
              <a-option value="rejected">已驳回</a-option>
              <a-option value="applied">已应用</a-option>
              <a-option value="draft">草稿</a-option>
              <a-option value="">全部</a-option>
            </a-select>
          </template>
          <a-spin :loading="loading">
            <a-empty v-if="changes.length === 0" description="无变更" />
            <div
              v-for="c in changes"
              :key="c.id"
              class="change-item"
              :class="{ active: selectedId === c.id }"
              @click="select(c)"
            >
              <div class="change-header">
                <a-tag :color="c.type === 'style' ? 'arcoblue' : 'purple'">
                  {{ c.type }}
                </a-tag>
                <a-tag :color="statusColor(c.status)">{{ c.status }}</a-tag>
                <span class="change-id">#{{ c.id }}</span>
              </div>
              <div class="change-path">{{ c.target_path }}</div>
              <div class="change-meta">
                {{ c.author }} · {{ c.updated_at }}
              </div>
            </div>
          </a-spin>
        </a-card>
      </a-col>

      <a-col :span="14">
        <a-card v-if="!selected" title="详情" class="detail-pane">
          <a-empty description="选择左侧变更查看详情" />
        </a-card>

        <a-card v-else :title="`变更 #${selected.id} · ${selected.target_path}`" class="detail-pane">
          <template #extra>
            <a-space>
              <a-button
                v-if="selected.status === 'pending_review'"
                type="primary"
                size="small"
                @click="review('approved')"
              >
                批准
              </a-button>
              <a-button
                v-if="selected.status === 'pending_review'"
                status="danger"
                size="small"
                @click="review('rejected')"
              >
                驳回
              </a-button>
              <a-button
                v-if="selected.status === 'approved'"
                type="primary"
                size="small"
                status="warning"
                @click="apply"
              >
                应用变更
              </a-button>
            </a-space>
          </template>

          <a-descriptions :column="2" size="small" style="margin-bottom: 16px">
            <a-descriptions-item label="作者">{{ selected.author }}</a-descriptions-item>
            <a-descriptions-item label="类型">{{ selected.type }}</a-descriptions-item>
            <a-descriptions-item label="状态">{{ selected.status }}</a-descriptions-item>
            <a-descriptions-item label="时间">{{ selected.updated_at }}</a-descriptions-item>
            <a-descriptions-item v-if="selected.description" label="说明" :span="2">
              {{ selected.description }}
            </a-descriptions-item>
          </a-descriptions>

          <a-tabs>
            <a-tab-pane key="diff" title="差异">
              <pre class="diff-view">{{ diffText }}</pre>
            </a-tab-pane>
            <a-tab-pane key="original" title="原始">
              <pre class="code-view">{{ selected.original }}</pre>
            </a-tab-pane>
            <a-tab-pane key="modified" title="修改后">
              <pre class="code-view">{{ selected.modified }}</pre>
            </a-tab-pane>
          </a-tabs>
        </a-card>
      </a-col>
    </a-row>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import api from '@/utils/api'
import { Message } from '@arco-design/web-vue'
import { diffLines } from 'diff'

const filter = ref('pending_review')
const changes = ref([])
const selected = ref(null)
const selectedId = ref(null)
const loading = ref(false)

function statusColor(s) {
  return {
    draft: 'gray',
    pending_review: 'orange',
    approved: 'green',
    rejected: 'red',
    applied: 'cyan'
  }[s] || 'gray'
}

async function load() {
  loading.value = true
  try {
    const res = await api.get('/changes' + (filter.value ? `?status=${filter.value}` : ''))
    changes.value = res.changes || []
    if (changes.value.length > 0 && !selected.value) {
      select(changes.value[0])
    }
  } catch (e) {
    Message.error('加载失败: ' + e.message)
  } finally {
    loading.value = false
  }
}

async function select(c) {
  selectedId.value = c.id
  try {
    const detail = await api.get(`/changes/${c.id}`)
    selected.value = detail
  } catch (e) {
    Message.error('加载详情失败: ' + e.message)
  }
}

const diffText = computed(() => {
  if (!selected.value) return ''
  const parts = diffLines(selected.value.original || '', selected.value.modified || '')
  return parts.map(p => {
    const prefix = p.added ? '+ ' : p.removed ? '- ' : '  '
    const cls = p.added ? 'add' : p.removed ? 'del' : 'ctx'
    return `<span class="${cls}">${escape(prefix + p.value).replace(/\n$/, '')}</span>`
  }).join('\n')
})

function escape(s) {
  return s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
}

async function review(action) {
  if (!selected.value) return
  try {
    await api.post(`/changes/${selected.value.id}/review`, {
      action,
      comment: action === 'approved' ? '审核通过' : '驳回'
    })
    Message.success(action === 'approved' ? '已批准' : '已驳回')
    await load()
    selected.value = null
    selectedId.value = null
  } catch (e) {
    Message.error('操作失败: ' + e.message)
  }
}

async function apply() {
  if (!selected.value) return
  try {
    await api.post(`/changes/${selected.value.id}/apply`)
    Message.success('变更已应用')
    await load()
    selected.value = null
    selectedId.value = null
  } catch (e) {
    Message.error('应用失败: ' + e.message)
  }
}

onMounted(load)
</script>

<style scoped>
.review { max-width: 1800px; }
.list-pane, .detail-pane {
  background: var(--bg-secondary);
  border: 1px solid var(--border-subtle);
  height: calc(100vh - 140px);
}
.list-pane :deep(.arco-card-body), .detail-pane :deep(.arco-card-body) {
  max-height: calc(100vh - 240px);
  overflow: auto;
}
.change-item {
  padding: 12px;
  border-bottom: 1px solid var(--border-subtle);
  cursor: pointer;
  transition: background 0.15s;
}
.change-item:hover { background: rgba(15, 155, 142, 0.06); }
.change-item.active {
  background: rgba(15, 155, 142, 0.12);
  border-left: 3px solid var(--accent-cyan);
}
.change-header { display: flex; gap: 6px; align-items: center; }
.change-id { margin-left: auto; color: var(--text-muted); font-family: var(--font-mono); font-size: 11px; }
.change-path {
  font-family: var(--font-mono);
  font-size: 12px;
  color: var(--text-primary);
  margin: 6px 0 2px;
  word-break: break-all;
}
.change-meta { color: var(--text-muted); font-size: 11px; }

.diff-view {
  background: #0d1117;
  color: #c9d1d9;
  padding: 12px;
  border-radius: 4px;
  font-family: var(--font-mono);
  font-size: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
  word-break: break-all;
  max-height: 60vh;
  overflow: auto;
}
.code-view {
  background: #0d1117;
  color: #c9d1d9;
  padding: 12px;
  border-radius: 4px;
  font-family: var(--font-mono);
  font-size: 12px;
  line-height: 1.6;
  white-space: pre-wrap;
  max-height: 60vh;
  overflow: auto;
}
:deep(.diff-view .add) { color: #3fb950; background: rgba(63, 185, 80, 0.1); }
:deep(.diff-view .del) { color: #f85149; background: rgba(248, 81, 73, 0.1); }
:deep(.diff-view .ctx) { color: #6e7681; }
</style>
