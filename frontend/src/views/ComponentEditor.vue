<template>
  <div class="editor-page">
    <a-page-header
      :title="name"
      :subtitle="sourcePath"
      @back="$router.back()"
    >
      <template #extra>
        <a-space>
          <a-button @click="reload">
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
      <a-card title="组件信息" class="left-pane">
        <a-descriptions :column="1" size="small">
          <a-descriptions-item label="名称"><span class="mono">{{ name }}</span></a-descriptions-item>
          <a-descriptions-item label="路径"><span class="mono small">{{ sourcePath }}</span></a-descriptions-item>
          <a-descriptions-item label="分类">
            <a-tag size="small" :color="componentInfo?.category === 'view' ? 'arcoblue' : 'gray'">
              {{ componentInfo?.category || '-' }}
            </a-tag>
          </a-descriptions-item>
        </a-descriptions>
        <a-divider />
        <div class="hint">
          <p><strong>样式编辑流程：</strong></p>
          <ol>
            <li>右侧代码框编辑 &lt;style&gt; 部分</li>
            <li>中间预览实时热重载</li>
            <li>满意后保存草稿 → 提交审核</li>
            <li>管理员通过后由 CI/CD 部署</li>
          </ol>
        </div>
        <a-alert v-if="currentChangeId" type="success" size="small" style="margin-top: 12px">
          当前关联变更 #{{ currentChangeId }}（草稿）
        </a-alert>
      </a-card>

      <a-card title="实时预览" class="center-pane">
        <template #extra>
          <a-button-group size="mini">
            <a-button @click="previewKey++">
              <template #icon><icon-refresh /></template>
              重建
            </a-button>
          </a-button-group>
        </template>
        <div class="preview-wrap">
          <iframe
            :key="previewKey"
            ref="previewFrame"
            class="preview-frame"
            sandbox="allow-scripts"
            :srcdoc="previewSrcdoc"
            @load="onPreviewLoad"
          />
          <div v-if="previewError" class="preview-error">
            <icon-exclamation-circle-fill />
            <span>{{ previewError }}</span>
          </div>
        </div>
      </a-card>

      <a-card title="组件源码" class="right-pane">
        <template #extra>
          <a-tag :color="dirty ? 'orange' : 'gray'" size="small">
            {{ dirty ? '已修改' : '未修改' }}
          </a-tag>
        </template>
        <a-tabs default-active-key="template" type="card" style="height: 100%;">
          <a-tab-pane key="template" title="HTML 模板">
            <a-textarea
              v-model="templateCode"
              class="code-editor"
              :auto-size="false"
              spellcheck="false"
            />
          </a-tab-pane>
          <a-tab-pane key="style" title="CSS 样式">
            <a-textarea
              v-model="styleCode"
              class="code-editor"
              :auto-size="false"
              spellcheck="false"
              @input="onStyleChange"
            />
          </a-tab-pane>
        </a-tabs>
      </a-card>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, nextTick, watch } from 'vue'
import { useRoute } from 'vue-router'
import api from '@/utils/api'
import { buildPreviewHtml, extractTemplate, extractStyle, replaceSFCParts } from '@/utils/preview'
import { Message } from '@arco-design/web-vue'
import {
  IconRefresh, IconSave, IconSend, IconExclamationCircleFill
} from '@arco-design/web-vue/es/icon'

const route = useRoute()
const name = route.params.name

const sourcePath = ref('')
const originalCode = ref('')
const templateCode = ref('')
const originalTemplate = ref('')
const previewTemplateCode = ref('')
const styleCode = ref('')
const originalStyle = ref('')
const componentInfo = ref(null)
const dirty = ref(false)
const saving = ref(false)
const currentChangeId = ref(null)
const previewKey = ref(0)
const previewError = ref('')
const previewFrame = ref(null)

const previewSrcdoc = computed(() =>
  buildPreviewHtml(styleCode.value, previewTemplateCode.value)
)

let debounceTimer = null
watch(templateCode, (newVal) => {
  dirty.value = templateCode.value !== originalTemplate.value || styleCode.value !== originalStyle.value
  if (debounceTimer) clearTimeout(debounceTimer)
  debounceTimer = setTimeout(() => {
    previewTemplateCode.value = newVal
  }, 500)
})

watch(styleCode, (newVal) => {
  dirty.value = templateCode.value !== originalTemplate.value || styleCode.value !== originalStyle.value
})

function onStyleChange() {
  nextTick(() => {
    const win = previewFrame.value?.contentWindow
    if (win?.__setupStyleHotReload) {
      try {
        win.__setupStyleHotReload(styleCode.value)
      } catch (e) { /* 静默 */ }
    }
  })
}

function onPreviewLoad() {
  previewError.value = ''
}

async function load() {
  try {
    const [comp, src] = await Promise.all([
      api.get('/components'),
      api.get('/components/' + encodeURIComponent(name))
    ])
    componentInfo.value = (comp.components || []).find(c => c.name === name)
    sourcePath.value = src.path
    originalCode.value = src.content
    originalTemplate.value = extractTemplate(src.content)
    templateCode.value = originalTemplate.value
    previewTemplateCode.value = originalTemplate.value
    originalStyle.value = extractStyle(src.content)
    styleCode.value = originalStyle.value
    dirty.value = false
  } catch (e) {
    Message.error('加载失败: ' + e.message)
  }
}

function reload() {
  previewKey.value++
  load()
}

async function saveDraft() {
  const newSFC = replaceSFCParts(originalCode.value, templateCode.value, styleCode.value)
  saving.value = true
  try {
    const res = await api.post(
      '/components/' + encodeURIComponent(name) + '/draft',
      { modified: newSFC, description: '模板与样式编辑 @ ' + new Date().toISOString() }
    )
    currentChangeId.value = res.id
    originalTemplate.value = templateCode.value
    originalStyle.value = styleCode.value
    originalCode.value = newSFC
    dirty.value = false
    Message.success('草稿 #' + res.id + ' 已保存')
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
      '/components/' + encodeURIComponent(name) + '/submit?change_id=' + currentChangeId.value
    )
    Message.success('已提交审核')
  } catch (e) {
    Message.error('提交失败: ' + e.message)
  }
}

onMounted(load)
</script>

<style scoped>
.editor-page { max-width: 1800px; }
.editor-grid {
  display: grid;
  grid-template-columns: 240px 1fr 1fr;
  gap: 12px;
  height: calc(100vh - 200px);
}
.left-pane, .center-pane, .right-pane {
  background: var(--bg-secondary);
  border: 1px solid var(--border-subtle);
}
.center-pane :deep(.arco-card-body), .right-pane :deep(.arco-card-body) {
  height: calc(100% - 46px);
  padding: 0;
}
.right-pane :deep(.arco-tabs) {
  display: flex;
  flex-direction: column;
  height: 100%;
}
.right-pane :deep(.arco-tabs-content) {
  flex: 1;
  height: 100%;
}
.right-pane :deep(.arco-tabs-content-list) {
  height: 100%;
}
.right-pane :deep(.arco-tabs-pane) {
  height: 100%;
}
.preview-wrap {
  position: relative;
  height: 100%;
  background: var(--bg-primary);
}
.preview-frame {
  width: 100%;
  height: 100%;
  border: none;
  background: var(--bg-primary);
}
.preview-error {
  position: absolute;
  top: 8px; left: 8px; right: 8px;
  background: rgba(248, 81, 73, 0.1);
  border: 1px solid var(--accent-danger);
  color: var(--accent-danger);
  padding: 8px;
  border-radius: 4px;
  font-size: 12px;
  display: flex;
  align-items: center;
  gap: 6px;
}
.code-editor {
  width: 100%;
  height: 100%;
  font-family: var(--font-mono);
  font-size: 13px;
  background: #0d1117;
  color: #c9d1d9;
  border: none;
  resize: none;
  padding: 12px;
  line-height: 1.5;
}
.mono { font-family: var(--font-mono); }
.mono.small { font-size: 11px; }
.hint { font-size: 12px; color: var(--text-secondary); }
.hint ol { padding-left: 20px; margin: 4px 0; }
.hint li { margin: 2px 0; }
</style>
