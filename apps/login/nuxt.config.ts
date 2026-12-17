import tailwindcss from '@tailwindcss/vite'

export default defineNuxtConfig({
  compatibilityDate: '2026-12-01',
  app: {
    baseURL: '/auth/',
    head: { titleTemplate: '%s · skillroute', link:[{ rel: 'icon', type: 'image/svg+xml', href: '/auth/favicon.svg' }] },
  },
  css: ['~/assets/styles.css'],
  modules: ['@nuxtjs/i18n'],
  i18n: {
    strategy: 'no_prefix',
    defaultLocale: 'zh-CN',
    locales: [
      { code: 'zh-CN', language: 'zh-CN' },
      { code: 'en-US', language: 'en-US' },
    ],
    detectBrowserLanguage: { useCookie: true, cookieKey: 'language', fallbackLocale: 'zh-CN' },
  },
  nitro: {
    externals: {
      traceInclude: ['./server/telemetry.mjs'],
    },
  },
  vite: { plugins: [tailwindcss()] },
})
