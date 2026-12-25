import { defineConfig, loadEnv } from 'vite'
import type { Plugin } from 'vite'
import vue from '@vitejs/plugin-vue'
import checker from 'vite-plugin-checker'
import { resolve, sep } from 'path'
import { cpSync, existsSync, readFileSync, statSync } from 'node:fs'

function escapeHtml(value: string): string {
  return value.replace(/[&<>"']/g, (character) => ({
    '&': '&amp;',
    '<': '&lt;',
    '>': '&gt;',
    '"': '&quot;',
    "'": '&#39;',
  })[character] || character)
}

function isSafeImageUrl(value: string): boolean {
  const trimmed = value.trim()
  if ((trimmed.startsWith('/') && !trimmed.startsWith('//')) || /^data:image\//i.test(trimmed)) {
    return true
  }
  try {
    const parsed = new URL(trimmed)
    return parsed.protocol === 'http:' || parsed.protocol === 'https:'
  } catch {
    return false
  }
}

function injectBranding(html: string, config: { site_name?: string; site_logo?: string }): string {
  let brandedHtml = html
  const siteName = config.site_name?.trim()
  if (siteName) {
    brandedHtml = brandedHtml.replace(
      /<title>[^<]*<\/title>/i,
      `<title>${escapeHtml(siteName)} - AI API Gateway</title>`,
    )
  }

  const siteLogo = config.site_logo?.trim()
  if (siteLogo && isSafeImageUrl(siteLogo)) {
    brandedHtml = brandedHtml.replace(
      /<link\s+rel=["']icon["'][^>]*>/i,
      `<link rel="icon" href="${escapeHtml(siteLogo)}" />`,
    )
  }
  return brandedHtml
}

/**
 * Vite 插件：开发模式下注入公开配置到 index.html
 * 与生产模式的后端注入行为保持一致，消除闪烁
 */
function canvasContentType(filePath: string): string {
  const extension = filePath.slice(filePath.lastIndexOf('.')).toLowerCase()
  return ({
    '.html': 'text/html; charset=utf-8',
    '.js': 'text/javascript; charset=utf-8',
    '.css': 'text/css; charset=utf-8',
    '.json': 'application/json; charset=utf-8',
    '.svg': 'image/svg+xml',
    '.png': 'image/png',
    '.jpg': 'image/jpeg',
    '.jpeg': 'image/jpeg',
    '.webp': 'image/webp',
    '.woff': 'font/woff',
    '.woff2': 'font/woff2',
    '.ico': 'image/x-icon',
  } as Record<string, string>)[extension] || 'application/octet-stream'
}

function canvasMiddleware(source: string) {
  const root = resolve(source)
  const indexFile = resolve(root, 'index.html')
  return (req: { url?: string; method?: string }, res: { statusCode: number; setHeader: (name: string, value: string) => void; end: (body?: Buffer) => void }, next: () => void) => {
    const pathname = (req.url || '').split('?')[0]
    if (req.method !== 'GET' && req.method !== 'HEAD') return next()
    if (pathname !== '/canvas' && !pathname.startsWith('/canvas/')) return next()
    let relative = pathname.slice('/canvas'.length).replace(/^\/+/, '')
    try { relative = decodeURIComponent(relative) } catch { res.statusCode = 400; return res.end() }
    const candidate = resolve(root, relative)
    if (candidate !== root && !candidate.startsWith(root + sep)) { res.statusCode = 404; return res.end() }
    let filePath = candidate
    try {
      if (!relative || statSync(candidate).isDirectory()) filePath = indexFile
      else if (!statSync(candidate).isFile()) throw new Error('not a file')
    } catch {
      // Extensionless deep links are handled by the canvas app; asset misses remain 404.
      if (!relative || !/[.][^/]+$/.test(relative)) filePath = indexFile
      else { res.statusCode = 404; res.setHeader('Cache-Control', 'no-store'); return res.end() }
    }
    try {
      const body = readFileSync(filePath)
      res.statusCode = 200
      res.setHeader('Content-Type', canvasContentType(filePath))
      res.setHeader('Cache-Control', 'no-store')
      return res.end(req.method === 'HEAD' ? undefined : body)
    } catch { res.statusCode = 404; res.setHeader('Cache-Control', 'no-store'); return res.end() }
  }
}

function copyCanvasPlugin(): Plugin {
  const source = resolve(__dirname, 'kedaya/canvas')
  return {
    name: 'copy-owned-canvas',
    configureServer(server) { server.middlewares.use(canvasMiddleware(source)) },
    configurePreviewServer(server) { server.middlewares.use(canvasMiddleware(source)) },
    writeBundle(options) {
      const destination = options.dir
      if (!destination) throw new Error('Vite output directory is required for canvas pass-through')
      if (!existsSync(resolve(source, 'index.html'))) throw new Error('Missing owned canvas source: ' + source)
      cpSync(source, resolve(destination, 'canvas'), { recursive: true, force: true })
    },
  }
}

function injectPublicSettings(backendUrl: string): Plugin {
  return {
    name: 'inject-public-settings',
    apply: 'serve',
    transformIndexHtml: {
      order: 'pre',
      async handler(html) {
        try {
          const response = await fetch(`${backendUrl}/api/v1/settings/public`, {
            signal: AbortSignal.timeout(2000)
          })
          if (response.ok) {
            const data = await response.json()
            if (data.code === 0 && data.data) {
              const script = `<script nonce=\"__CSP_NONCE_VALUE__\">window.__APP_CONFIG__=${JSON.stringify(data.data).replace(/</g, '\\u003c')};</script>`
              return injectBranding(html, data.data).replace('</head>', `${script}\n</head>`)
            }
          }
        } catch (e) {
          console.warn('[vite] 无法获取公开配置，将回退到 API 调用:', (e as Error).message)
        }
        return html
      }
    }
  }
}

export default defineConfig(({ mode }) => {
  // 加载环境变量
  const env = loadEnv(mode, process.cwd(), '')
  const backendUrl = env.VITE_DEV_PROXY_TARGET || 'http://localhost:8080'
  const devPort = Number(env.VITE_DEV_PORT || 3000)

  return {
    plugins: [
      vue(),
      checker({
        vueTsc: true
      }),
      injectPublicSettings(backendUrl),
      copyCanvasPlugin()
    ],
  resolve: {
    alias: {
      '@': resolve(__dirname, 'src'),
      // 使用 vue-i18n 运行时版本，避免 CSP unsafe-eval 问题；
      // v10 起 JIT 编译恒开启，消息编译为 AST 对象而非 JS 代码，无需 unsafe-eval
      'vue-i18n': 'vue-i18n/dist/vue-i18n.runtime.esm-bundler.js'
    }
  },
  build: {
    outDir: '../backend/internal/web/dist',
    emptyOutDir: true,
    rollupOptions: {
      output: {
        /**
         * 手动分包配置
         * 分离第三方库并按功能合并应用代码，避免循环依赖
         */
        manualChunks(id: string) {
          if (id.includes('node_modules')) {
            // Vue 核心库
            if (
              id.includes('/vue/') ||
              id.includes('/vue-router/') ||
              id.includes('/pinia/') ||
              id.includes('/@vue/')
            ) {
              return 'vendor-vue'
            }

            // UI 工具库（较大，单独分离）
            if (id.includes('/@vueuse/') || id.includes('/xlsx/')) {
              return 'vendor-ui'
            }

            // 图表库
            if (id.includes('/chart.js/') || id.includes('/vue-chartjs/')) {
              return 'vendor-chart'
            }

            // 国际化
            if (id.includes('/vue-i18n/') || id.includes('/@intlify/')) {
              return 'vendor-i18n'
            }

            // Stripe 仅在支付流程中按需加载，避免进入首页公共依赖。
            if (id.includes('/@stripe/stripe-js/')) {
              return 'vendor-stripe'
            }

            // 其他小型第三方库合并
            return 'vendor-misc'
          }

          // 应用代码：按入口点自动分包，不手动干预
          // 这样可以避免循环依赖，同时保持合理的 chunk 数量
        }
      }
    }
  },
    server: {
      host: '0.0.0.0',
      port: devPort,
      proxy: {
        '/api': {
          target: backendUrl,
          changeOrigin: true
        },
        '/v1': {
          target: backendUrl,
          changeOrigin: true
        },
        '/setup': {
          target: backendUrl,
          changeOrigin: true
        }
      }
    }
  }
})
