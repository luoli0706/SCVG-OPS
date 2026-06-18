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

      <a-spin :loading="loading" tip="构建图谱中..." class="graph-spin">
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
const collapsedPaths = ref(new Set())
let graph = null

async function load() {
  loading.value = true
  try {
    const res = await api.get('/kb/graph')
    nodes.value = res.nodes || []
    edges.value = res.edges || []
  } catch (e) {
    Message.error('加载图谱失败: ' + e.message)
  } finally {
    loading.value = false
  }
  await nextTick()
  renderGraph()
}

function toggleCollapse(path) {
  if (collapsedPaths.value.has(path)) {
    collapsedPaths.value.delete(path)
  } else {
    collapsedPaths.value.add(path)
  }
  renderGraph()
}

// 根据 layout 选择配置
const layoutCfg = {
  tree: { type: 'dagre', rankdir: 'TB', nodesep: 15, ranksep: 40 },
  mindmap: { type: 'dagre', rankdir: 'LR', nodesep: 15, ranksep: 40 },
  force: { type: 'force', preventOverlap: true, linkDistance: 80 }
}

function renderGraph() {
  if (!graphContainer.value) return

  // 1. 过滤已折叠目录的子孙节点
  const visibleNodes = nodes.value.filter(n => {
    if (n.path === 'root') return true
    for (const cp of collapsedPaths.value) {
      if (n.path !== cp && n.path.startsWith(cp + '/')) {
        return false
      }
    }
    return true
  })

  const visibleNodeIds = new Set(visibleNodes.map(n => n.path))

  // 2. 过滤连线，确保两端节点均可见
  const visibleEdges = edges.value.filter(
    e => visibleNodeIds.has(e.source) && visibleNodeIds.has(e.target)
  )

  // 转换数据为 G6 格式
  const g6Nodes = visibleNodes.map(n => {
    const isDir = n.is_dir
    const title = n.title || n.path
    const isCollapsed = collapsedPaths.value.has(n.path)
    let labelText = (isDir ? '📁 ' : '📄 ') + title
    if (isDir && isCollapsed) {
      labelText += ' (已折叠)'
    }
    return {
      id: n.path,
      style: {
        fill: isDir ? (isCollapsed ? '#e6a817' : '#0f9b8e') : '#16213e',
        stroke: isDir ? '#e6a817' : '#0f9b8e',
        labelText: labelText,
      },
      data: { title: n.title, level: n.heading_level, path: n.path, isDir: isDir }
    }
  })

  const g6Edges = visibleEdges.map((e, i) => ({
    id: `e-${i}`,
    source: e.source,
    target: e.target
  }))

  if (graph) {
    graph.setData({ nodes: g6Nodes, edges: g6Edges })
    graph.setLayout(layoutCfg[layout.value])
    graph.render()
    return
  }

  graph = new Graph({
    container: graphContainer.value,
    width: graphContainer.value.clientWidth,
    height: graphContainer.value.clientHeight,
    autoFit: 'center',
    autoResize: true,
    data: { nodes: g6Nodes, edges: g6Edges },
    node: {
      type: 'rect',
      style: {
        size: [160, 32],
        radius: 4,
        lineWidth: 1,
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
    const nodeId = evt.target.id
    const nodeData = graph.getNodeData(nodeId)
    if (!nodeData || !nodeData.data) return

    const path = nodeData.data.path
    const isDir = nodeData.data.isDir

    if (path && isDir && path !== 'root') {
      toggleCollapse(path)
    } else if (path && !isDir && path !== 'root') {
      // 跳转到编辑器
      const editorPath = path.replace(/\.md$/, '')
      router.push({ name: 'KnowledgeEditor', params: { path: editorPath } })
    }
  })

  window.graph = graph
  window.toggleCollapse = toggleCollapse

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
.graph-spin {
  display: block;
  width: 100%;
}
.graph-container {
  width: 100%;
  height: calc(100vh - 240px);
  min-height: 500px;
  background: var(--bg-primary);
  border: 1px solid var(--border-subtle);
  border-radius: 4px;
}
</style>
