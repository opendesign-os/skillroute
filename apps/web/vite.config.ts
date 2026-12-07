import tailwindcss from '@tailwindcss/vite'
import { tanstackRouter } from '@tanstack/router-plugin/vite'
import vue from '@vitejs/plugin-vue'
import { defineConfig } from 'vite'

export default defineConfig({
  server: {
    port: 5180,
    strictPort: true,
    proxy: {
      '/router': { target: 'http://127.0.0.1:8300', rewrite: (path) => path.replace(/^\/router/, '') },
      '/encoder': { target: 'http://127.0.0.1:8100', rewrite: (path) => path.replace(/^\/encoder/, '') },
      '^/(skills|events|reviews|sources|uploads|namespaces|caller|health|rebuild)(/|\\?|$)': {
        target: 'http://127.0.0.1:8200',
        bypass: (request) => (request.headers.accept?.includes('text/html') ? '/index.html' : undefined),
      },
    },
  },
  preview: { port: 5181, strictPort: true },
  plugins: [tailwindcss(), tanstackRouter({ target: 'vue', autoCodeSplitting: true }), vue()],
  define: {
    __VUE_I18N_FULL_INSTALL__: false,
    __VUE_I18N_LEGACY_API__: false,
  },
})
