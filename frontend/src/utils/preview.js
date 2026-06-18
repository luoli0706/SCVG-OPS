// 单组件 SFC 预览 iframe 内容生成器
// 拆为独立模块避免 Vue SFC 解析器对模板字面量中的 HTML 标签报错

const LT = String.fromCharCode(60)

export function buildPreviewHtml(style, template) {
  return [
    LT + '!DOCTYPE html>',
    LT + 'html>',
    LT + 'head>',
    LT + 'meta charset="utf-8" />',
    LT + 'link rel="stylesheet" href="https://unpkg.com/@arco-design/web-vue@2.57.0/dist/arco.css">',
    LT + 'style id="design-tokens">' + getDesignTokens() + LT + '/style>',
    LT + 'style id="component-style">' + style + LT + '/style>',
    LT + '/head>',
    LT + 'body>',
    LT + 'div id="app">' + LT + '/div>',
    LT + 'script type="module">',
    'import { createApp, defineComponent, h } from "https://unpkg.com/vue@3.5.17/dist/vue.esm-browser.prod.js"',
    'import ArcoVue from "https://unpkg.com/@arco-design/web-vue@2.57.0/dist/arco.es.js"',
    'window.__template = ' + JSON.stringify(template),
    'window.__setupStyleHotReload = function(newStyle) {',
    '  const el = document.getElementById("component-style")',
    '  if (el) el.textContent = newStyle',
    '}',
    'const { compile } = await import("https://unpkg.com/@vue/compiler-dom@3.5.17/dist/compiler-dom.esm-browser.js")',
    'const { code: renderCode } = compile(window.__template, { mode: "function", prefixIdentifiers: true })',
    'const Comp = defineComponent({',
    '  name: "Preview",',
    '  setup() {',
    '    return () => {',
    '      try {',
    '        const fn = new Function("h", "return " + renderCode)',
    '        return fn(h)',
    '      } catch (e) {',
    '        return h("div", { style: "color: red" }, "模板渲染错误: " + e.message)',
    '      }',
    '    }',
    '  }',
    '})',
    'const app = createApp(Comp)',
    'app.use(ArcoVue)',
    'app.mount("#app")',
    'window.__ready = true',
    LT + '/script>',
    LT + '/body>',
    LT + '/html>'
  ].join('\n')
}

export function extractTemplate(sfc) {
  const m = sfc && sfc.match(/<template>([\s\S]*?)<\/template>/i)
  return m ? m[1].trim() : '<div>无 template</div>'
}

export function extractStyle(sfc) {
  const m = sfc && sfc.match(/<style[^>]*>([\s\S]*?)<\/style>/i)
  return m ? m[1] : ''
}

export function replaceStyle(sfc, newStyle) {
  if (/<style[^>]*>[\s\S]*?<\/style>/i.test(sfc)) {
    return sfc.replace(/<style[^>]*>[\s\S]*?<\/style>/i, '<style>\n' + newStyle + '\n</style>')
  }
  return sfc + '\n\n<style>\n' + newStyle + '\n</style>\n'
}

function getDesignTokens() {
  return [
    ':root {',
    '  --bg-primary: #1a1a2e;',
    '  --bg-secondary: #16213e;',
    '  --accent-cyan: #0f9b8e;',
    '  --accent-amber: #e6a817;',
    '  --text-primary: #e5e5e5;',
    '  --text-secondary: rgba(229, 229, 229, 0.72);',
    '}',
    'body { margin: 0; padding: 16px; background: var(--bg-primary); color: var(--text-primary); }'
  ].join('\n')
}
