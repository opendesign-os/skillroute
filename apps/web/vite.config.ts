import tailwindcss from '@tailwindcss/vite'
import { createEnv } from '@t3-oss/env-core'
import { tanstackRouter } from '@tanstack/router-plugin/vite'
import vue from '@vitejs/plugin-vue'
import { defineConfig, loadEnv } from 'vite'
import { z } from 'zod'

export default defineConfig(({ command, mode }) => {
  const env = createEnv({
    server: {
      HOST: z.string(),
      PORT: z.coerce.number().int(),
      LOGIN_URL: z.url(),
      INGEST_URL: z.url(),
      ROUTER_URL: z.url(),
      ENCODER_URL: z.url(),
    },
    runtimeEnv: loadEnv(mode, process.cwd(), ''),
    emptyStringAsUndefined: true,
    skipValidation: command === 'build',
  })

  return {
    server: {
      host: env.HOST,
      port: env.PORT,
      strictPort: true,
      proxy: {
        '/auth': { target: env.LOGIN_URL, xfwd: true },
        '^/\\.well-known/(oauth-authorization-server|openid-configuration)/auth': {
          target: env.LOGIN_URL,
          rewrite: (path) => path.replace(/^\/\.well-known\/([^/]+)\/auth/, '/auth/.well-known/$1'),
        },
        '^/\\.well-known/oauth-protected-resource(/mcp)?$': env.INGEST_URL,
        '^/\\.well-known/oauth-protected-resource/router': {
          target: env.ROUTER_URL,
          rewrite: (path) => path.replace('/oauth-protected-resource/router', '/oauth-protected-resource'),
        },
        '/router': { target: env.ROUTER_URL, rewrite: (path) => path.replace(/^\/router/, '') },
        '/encoder': { target: env.ENCODER_URL, rewrite: (path) => path.replace(/^\/encoder/, '') },
        '^/(skills|reviews|sources|uploads|mcp|namespaces|availability|blobs|health|rebuild|me|registry|nodes|members|groups|keys|roles|bindings|requests|audits|checks|impersonations|tenants)(/|\\?|$)': {
          target: env.INGEST_URL,
          bypass: (request) => (request.headers.accept?.includes('text/html') ? '/index.html' : undefined),
        },
      },
    },
    plugins: [tailwindcss(), tanstackRouter({ target: 'vue', autoCodeSplitting: true }), vue()],
    define: {
      __VUE_I18N_FULL_INSTALL__: false,
      __VUE_I18N_LEGACY_API__: false,
    },
  }
})
