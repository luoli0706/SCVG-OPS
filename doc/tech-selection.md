# SCVG-OPS 技术选型推荐

> 2026-06-15

## 一、知识图谱可视化库

### 候选方案对比

| 维度 | AntV G6 v5 | ECharts + vue-echarts | D3.js | Vue Flow |
|------|-----------|----------------------|-------|----------|
| **最新版本** | 5.3.1 (2026-05) | 6.1.0 (2026-05) | 7.9.0 (2024-03) | 1.48.2 (2026-01) |
| **体积 (gzip)** | ~400-500 KB | ~800 KB | ~30-80 KB (模块化) | ~100-120 KB |
| **树形布局** | ✅ 4 种变体 | ✅ 1 种变体 | ✅ 2 种 (需 DIY) | ❌ 需 dagre |
| **脑图布局** | ✅ **原生 mindmap** | ❌ 无原生支持 | ⚠️ DIY | ❌ 需自定义 |
| **力导向图** | ✅ 5+ 种变体 | ✅ force 布局 | ✅ d3-force | ❌ 需 d3-force |
| **Vue3 集成** | ⚠️ 中等 (手动生命周期) | ✅ 优秀 (vue-echarts) | ⚠️ 低 (手动 DOM) | ✅ **最佳 (原生 Vue3)** |
| **拖拽排列** | ✅ 内置 | ⚠️ 有限 | ⚠️ DIY (d3-drag) | ✅ **内置** |
| **展开折叠** | ✅ **内置** | ✅ 内置 (tree) | ⚠️ DIY | ⚠️ DIY |
| **TypeScript** | ✅ 完整 | ✅ 完整 | ⚠️ 社区类型 | ✅ 完整 |
| **维护活跃度** | 非常活跃 | 非常活跃 | 稳定 (不再大更新) | 非常活跃 |
| **学习曲线** | 陡峭 | 中等 | 陡峭 | 低 |

### 🏆 推荐：AntV G6 v5

**理由**：

1. **唯一原生支持全部三种布局**（树形、脑图、力导向图），无需拼凑多个库
2. 内置交互能力最完善（展开/折叠、拖拽、缩放、点击选择）
3. 中文生态完善（蚂蚁集团出品），文档和社区以中文为主，与项目语境匹配
4. 体积虽大但可接受，且 OPS 前端只需在这一个页面加载

**备选方案**：

- 如果脑图不是刚需 → **ECharts + vue-echarts**（Vue3 集成最顺滑，树形+力导向足够）
- 如果追求最小体积和完全控制 → **Vue Flow + dagre + d3-force**（Vue3 原生体验最好，但需自己实现布局计算）

---

## 二、单组件 Vue SFC 渲染器

### 候选方案对比

| 维度 | compiler-sfc + createApp | vue3-sfc-loader | vue-live | Storybook 模式 | Vite 编译管线 |
|------|-------------------------|-----------------|----------|---------------|-------------|
| **维护状态** | ✅ Vue 核心 (3.5.38) | ❌ 停滞 (2024-02) | ❌ 停滞 (2023-06) | ✅ 参考 (不安装) | ✅ Vite 核心 |
| **Vue3 + script setup** | ✅ 完整 | ⚠️ 不可靠 | ❌ 仅 template | ✅ 完整 | ✅ 完整 |
| **Arco Design** | ✅ 全局注册+CSS | ❌ 需手动打包 | ⚠️ 仅 template | ✅ 完整 | ✅ 完整 |
| **样式热重载** | ✅ **CSS 标签替换** | ❌ 无 | ❌ 无 | ✅ Vite HMR | ✅ Vite HMR |
| **iframe 沙箱** | ✅ allow-scripts | ✅ | ✅ | ✅ 验证过 | ✅ |
| **客户端体积** | ~230 KB (可懒加载) | 重 (模块解析器) | ~230 KB | N/A | 零 (服务端) |
| **服务端依赖** | 无 | 无 | 无 | Vite dev server | Vite dev server |
| **实现难度** | 低-中 | 中-高 | 低 (但不够用) | 中 (仅参考) | 中-高 |

### 🏆 推荐：@vue/compiler-sfc + createApp（浏览器端编译）

**理由**：

1. **Vue 核心库**，维护最活跃，与 Vue 版本完全同步
2. **样式热重载最简单**：编辑 CSS 时仅替换 iframe 中的 `<style>` 标签内容，无需重编译组件，接近即时反馈
3. **无服务端依赖**：编译在浏览器中完成，不依赖 Vite dev server
4. **iframe + postMessage 架构**参考 Storybook 验证过的模式，安全隔离

**架构**：

```
主窗口 (OPS 前端)
  ├── 样式编辑器 (CSS 变量 / 源码)
  │
  └── <iframe sandbox="allow-scripts">
        ├── <link> Arco Design CSS
        ├── <style id="design-tokens"> 主站 CSS 变量
        ├── <style id="component-styles"> 组件样式 (热替换)
        └── <div id="app">
              createApp(编译后组件, mockProps)
                .use(ArcoVue)
                .mount('#app')
```

**关键实现点**：

- `@vue/compiler-sfc` 通过 `import()` 动态懒加载，不影响主 bundle
- iframe 内使用 Vue 的 runtime-compiler 构建 (`vue.esm-bundler.js`)
- 样式变更流程：编辑器 → postMessage → iframe 替换 `<style>` 内容 → 即时生效
- Mock props 通过解析组件 props 定义自动生成默认值，也可手动覆盖
- CSS 变量从主文档 `getComputedStyle` 读取，注入 iframe 保持主题一致

**升级路径**：

如果未来需要完整的 script 执行（不只是样式预览），可升级到 Vite 编译管线方案（Approach 5），获得完整组件功能。

---

## 三、选型总结

| 选型项 | 推荐方案 | 备选 |
|--------|---------|------|
| 知识图谱可视化 | **AntV G6 v5** | ECharts (无需脑图时) / Vue Flow+dagre+d3-force |
| 单组件渲染器 | **@vue/compiler-sfc + createApp** | Vite 编译管线 (需完整 script 时升级) |
