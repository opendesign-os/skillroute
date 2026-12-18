<script setup lang="ts">
import { useTitle } from '@vueuse/core'
import { onMounted, useTemplateRef } from 'vue'
import { useI18n } from 'vue-i18n'
import spec from '../../../../docs/openapi.json?url'

const { t } = useI18n()
const host = useTemplateRef<HTMLElement>('host')

useTitle(() => `${t('docs.title')} · ${t('app.name')}`)

onMounted(async () => {
  const [{ default: SwaggerUIBundle }] = await Promise.all([import('swagger-ui-dist/swagger-ui-es-bundle.js'), import('swagger-ui-dist/swagger-ui.css')])
  SwaggerUIBundle({ domNode: host.value!, url: spec, deepLinking: true, persistAuthorization: true, displayRequestDuration: true, filter: true, docExpansion: 'list', defaultModelsExpandDepth: 0 })
})
</script>

<template>
  <main ref="host" class="min-h-svh bg-white [color-scheme:light]" />
</template>
