<template>
  <div class="ops-chat">
    <a-card title="视小姬 · 运维对话" class="chat-pane">
      <template #extra>
        <a-tag color="orange">阶段 3 待集成</a-tag>
      </template>

      <a-alert type="info" style="margin-bottom: 16px">
        此页是阶段 3（视小姬 OPS Tools 集成）的占位。届时：
        <ol style="margin: 8px 0; padding-left: 20px">
          <li>拷贝 <code>ai-backend</code> 到 <code>SCVG-OPS/shixiaoji/</code></li>
          <li>在 ReACT Agent 中新增 <code>ops-tools.ts</code>（list_components / update_kb_node 等）</li>
          <li>主站 AIAssistant.vue 加"进入运维模式"按钮，跳转并自动挂载 OPS Tools</li>
        </ol>
      </a-alert>

      <div class="mock-chat">
        <div class="msg user">
          <div class="bubble user-bubble">
            把 FAQ 里关于入社流程的内容更新为：需提交2个作品经审核通过
          </div>
        </div>
        <div class="msg ai">
          <div class="bubble ai-bubble">
            好的，我来生成修改方案。<br/>
            <span class="thinking">[OpsTool] ops_read_kb_node("常见问答FAQ/入社流程")</span><br/>
            <span class="thinking">[OpsTool] ops_update_kb_node(path, modified, desc)</span><br/>
            ✓ 草稿 #42 已创建。
          </div>
        </div>
        <div class="preview-card">
          <div class="preview-header">
            <icon-file />
            <span>变更预览 · 草稿 #42</span>
            <a-space style="margin-left: auto">
              <a-button type="primary" size="mini">确认应用</a-button>
              <a-button size="mini">拒绝</a-button>
            </a-space>
          </div>
          <pre class="preview-diff">- 旧: 入社需提交3个作品
+ 新: 入社需提交2个作品，经审核通过</pre>
        </div>
      </div>
    </a-card>
  </div>
</template>

<script setup>
import { IconFile } from '@arco-design/web-vue/es/icon'
</script>

<style scoped>
.ops-chat { max-width: 1200px; }
.chat-pane {
  background: var(--bg-secondary);
  border: 1px solid var(--border-subtle);
  min-height: calc(100vh - 140px);
}
.mock-chat {
  display: flex;
  flex-direction: column;
  gap: 16px;
  padding: 8px;
}
.msg { display: flex; }
.msg.user { justify-content: flex-end; }
.bubble {
  max-width: 70%;
  padding: 10px 14px;
  border-radius: 8px;
  line-height: 1.6;
}
.user-bubble {
  background: rgba(15, 155, 142, 0.15);
  border: 1px solid var(--accent-cyan);
}
.ai-bubble {
  background: var(--bg-elevated);
  border: 1px solid var(--border-subtle);
}
.thinking { color: var(--text-muted); font-family: var(--font-mono); font-size: 12px; }
.preview-card {
  background: var(--bg-elevated);
  border: 1px solid var(--accent-amber);
  border-radius: 8px;
  padding: 12px;
}
.preview-header {
  display: flex;
  align-items: center;
  gap: 8px;
  color: var(--accent-amber);
  margin-bottom: 8px;
  font-weight: 600;
}
.preview-diff {
  background: #0d1117;
  color: #c9d1d9;
  padding: 10px;
  border-radius: 4px;
  font-family: var(--font-mono);
  font-size: 12px;
  margin: 0;
}
</style>
