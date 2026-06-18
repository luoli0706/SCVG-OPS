<template>
  <div class="kb-graph">
    <a-card>
      <template #title>
        <span>知识图谱</span>
        <a-tag style="margin-left:8px">{{ nodes.length }} 节点 / {{ edges.length }} 关联</a-tag>
      </template>
      <template #extra>
        <a-radio-group v-model="layout" type="button" size="small" @change="renderGraph">
          <a-radio value="tree">树形</a-radio>
          <a-radio value="mindmap">脑图</a-radio>
          <a-radio value="force">力导向</a-radio>
        </a-radio-group>
        <a-button
          size="small"
          style="margin-left: 8px"
          @click="load"
          :loading="loading"
        >
          <template #icon><icon-refresh /></template>
          重建
        </a-button>
      </template>

      <a-spin :loading="loading" tip="构建图谱中...">
        <div ref="graphContainer" class="graph-container"></div>
      </a-spin>

      <a-empty v-if="!loading && nodes.length === 0" description="知识库为空" />
    </a-card>
  </div>
</template>

<script setup>
import { ref, onMounted, onUnmounted, nextTick, watch } from 'vue'
import { useRouter } from 'vue-router'
import api from '@/utils/api'
import { Message } from '@arco-design/web-vue'
import { IconRefresh } from '@arco-design/web-vue/es/icon'
import { Graph } from '@antv/g6'

const router = useRouter()
const graphContainer = ref(null)
const loading = ref(false)
const layout = ref('tree')
const nodes = ref([])
const edges = ref([])
let graph = null

async function load() {
  loading.value = true
  try {
    const res = await api.get('/kb/graph')
    nodes.value = res.nodes || []
    edges.value = res.edges || []
    await nextTick()
    renderGraph()
  } catch (e) {
    Message.error('加载图谱失败: ' + e.message)
  } finally {
    loading.value = false
  }
}

function renderGraph() {
  if (!graphContainer.value) return
  if (graph) {
    graph.destroy()
    graph = null
  }

  // 转换数据为 G6 格式
  const g6Nodes = nodes.value.map(n => ({
    id: n.path,
    data: { title: n.title, level: n.heading_level, path: n.path }
  }))
  const g6Edges = edges.value.map((e, i) => ({
    id: `e-${i}`,
    source: e.source,
    target: e.target
  }))

  // 根据 layout 选择配置
  const layoutCfg = {
    tree: { type: 'dendrogram', direction: 'TB' },
    mindmap: { type: 'mindmap', direction: 'H' },
    force: { type: 'force', preventOverlap: true, linkDistance: 120 }
  }

  graph = new Graph({
    container: graphContainer.value,
    autoFit: 'view',
    data: { nodes: g6Nodes, edges: g6Edges },
    node: {
      type: 'rect',
      style: {
        size: [160, 32],
        radius: 4,
        fill: '#16213e',
        stroke: '#0f9b8e',
        lineWidth: 1,
        labelText: d => d.data.title || d.id,
        labelFill: '#e5e5e5',
        labelFontSize: 12,
        labelPlacement: 'center'
      }
    },
    edge: {
      type: 'line',
      style: { stroke: 'rgba(15, 155, 142, 0.4)', lineWidth: 1 }
    },
    layout: layoutCfg[layout.value],
    behaviors: ['drag-canvas', 'zoom-canvas', 'drag-element']
  })

  graph.on('node:click', evt => {
    const path = evt.target.data.path
    if (path) {
      // 跳转到编辑器
      const editorPath = path.replace(/\.md$/, '')
      router.push({ name: 'KnowledgeEditor', params: { path: editorPath } })
    }
  })

  graph.render()
}

onUnmounted(() => {
  if (graph) {
    graph.destroy()
    graph = null
  }
})

watch(layout, () => renderGraph())

onMounted(load)
</script>

<style scoped>
.kb-graph { max-width: 1800px; }
.graph-container {
  width: 100%;
  height: calc(100vh - 240px);
  min-height: 500px;
  background: var(--bg-primary);
  border: 1px solid var(--border-subtle);
  border-radius: 4px;
}
</style>
