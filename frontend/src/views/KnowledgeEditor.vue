<template>
  <div class="kb-editor">
    <a-page-header
      :title="displayTitle"
      :subtitle="path"
      @back="$router.back()"
    >
      <template #extra>
        <a-space>
          <a-button @click="reload" :loading="loading">
            <template #icon><icon-refresh /></template>
            重新加载
          </a-button>
          <a-button @click="saveDraft" :loading="saving" :disabled="!dirty">
            <template #icon><icon-save /></template>
            保存草稿
          </a-button>
          <a-button type="primary" @click="submit" :disabled="!currentChangeId">
            <template #icon><icon-send /></template>
            提交审核
          </a-button>
        </a-space>
      </template>
    </a-page-header>

    <div class="editor-grid">
      <a-card title="编辑器" class="edit-pane">
        <a-textarea
          v-model="content"
          class="md-editor"
          :auto-size="false"
          spellcheck="false"
          @input="onContentChange"
        />
      </a-card>
      <a-card title="预览" class="preview-pane">
        <div class="md-preview" v-html="renderedHtml"></div>
      </a-card>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import api from '@/utils/api'
import { Message } from '@arco-design/web-vue'
import { IconRefresh, IconSave, IconSend } from '@arco-design/web-vue/es/icon'

const route = useRoute()
const path = route.params.path

const loading = ref(false)
const saving = ref(false)
const original = ref('')
const content = ref('')
const dirty = ref(false)
const currentChangeId = ref(null)

const displayTitle = computed(() => {
  const first = content.value.split('\n').find(l => l.startsWith('# '))
  return first ? first.replace(/^#\s*/, '').trim() : path
})

const renderedHtml = computed(() => mdToHtml(content.value))

// 极简 Markdown 渲染（标题/粗体/斜体/代码/链接/列表）
function mdToHtml(md) {
  if (!md) return '<p style="color: var(--text-muted)">空内容</p>'
  const esc = s => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
  return md
    .split('\n')
    .map(line => {
      if (/^# (.+)/.test(line)) return `<h1>${esc(line.slice(2))}</h1>`
      if (/^## (.+)/.test(line)) return `<h2>${esc(line.slice(3))}</h2>`
      if (/^### (.+)/.test(line)) return `<h3>${esc(line.slice(4))}</h3>`
      if (/^#### (.+)/.test(line)) return `<h4>${esc(line.slice(5))}</h4>`
      if (/^[\*\-\+] (.+)/.test(line)) return `<li>${esc(line.slice(2))}</li>`
      if (/^\d+\. (.+)/.test(line)) return `<li>${esc(line.replace(/^\d+\.\s*/, ''))}</li>`
      if (line.trim() === '') return '<br/>'
      let html = esc(line)
      html = html.replace(/`([^`]+)`/g, '<code>$1</code>')
      html = html.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>')
      html = html.replace(/\*([^*]+)\*/g, '<em>$1</em>')
      html = html.replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="$2">$1</a>')
      return `<p>${html}</p>`
    })
    .join('\n')
    .replace(/(<li>.*<\/li>(?:<br\/>)*)+/g, m => `<ul>${m.replace(/<br\/>/g, '')}</ul>`)
}

function onContentChange() {
  dirty.value = content.value !== original.value
}

async function load() {
  loading.value = true
  try {
    const res = await api.get(`/kb/nodes/${encodeURIComponent(path)}`)
    original.value = res.content
    content.value = res.content
    dirty.value = false
  } catch (e) {
    // 新节点场景
    original.value = ''
    content.value = `# ${path}\n\n请输入内容...`
    dirty.value = true
  } finally {
    loading.value = false
  }
}

function reload() {
  load()
}

async function saveDraft() {
  saving.value = true
  try {
    const res = await api.post(
      `/kb/nodes/${encodeURIComponent(path)}/draft`,
      {
        modified: content.value,
        description: `知识库编辑 @ ${new Date().toISOString()}`
      }
    )
    currentChangeId.value = res.id
    original.value = content.value
    dirty.value = false
    Message.success(`草稿 #${res.id} 已保存`)
  } catch (e) {
    Message.error('保存失败: ' + e.message)
  } finally {
    saving.value = false
  }
}

async function submit() {
  if (!currentChangeId.value) {
    Message.warning('请先保存草稿')
    return
  }
  try {
    await api.post(
      `/kb/nodes/${encodeURIComponent(path)}/submit?change_id=${currentChangeId.value}`
    )
    Message.success('已提交审核')
  } catch (e) {
    Message.error('提交失败: ' + e.message)
  }
}

onMounted(load)
</script>

<style scoped>
.kb-editor { max-width: 1800px; }
.editor-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
  height: calc(100vh - 200px);
}
.edit-pane, .preview-pane {
  background: var(--bg-secondary);
  border: 1px solid var(--border-subtle);
}
.edit-pane :deep(.arco-card-body),
.preview-pane :deep(.arco-card-body) {
  height: calc(100% - 46px);
  padding: 0;
}
.md-editor {
  width: 100%;
  height: 100%;
  font-family: var(--font-mono);
  font-size: 13px;
  background: #0d1117;
  color: #c9d1d9;
  border: none;
  resize: none;
  padding: 16px;
  line-height: 1.6;
}
.md-preview {
  padding: 16px 24px;
  height: 100%;
  overflow: auto;
  line-height: 1.7;
}
.md-preview h1, .md-preview h2, .md-preview h3, .md-preview h4 {
  color: var(--accent-cyan);
  margin: 16px 0 8px;
  border-bottom: 1px solid var(--border-subtle);
  padding-bottom: 4px;
}
.md-preview h1 { font-size: 22px; }
.md-preview h2 { font-size: 18px; }
.md-preview h3 { font-size: 16px; }
.md-preview code {
  background: rgba(255, 255, 255, 0.06);
  padding: 1px 6px;
  border-radius: 3px;
  font-size: 12px;
  color: var(--accent-amber);
}
.md-preview a { color: var(--accent-cyan); }
.md-preview ul { padding-left: 24px; }
</style>
