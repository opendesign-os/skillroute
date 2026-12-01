<script setup lang="ts">
import { TriangleAlert } from '@lucide/vue'
import { Button } from '@skillroute/shadcn/components/button'
import { useI18n } from 'vue-i18n'
import Notice from '../components/Notice.vue'

defineProps<{ error: Error }>()

const { t } = useI18n()

const reload = () => window.location.reload()
</script>

<template>
  <main class="grid min-h-svh place-items-center bg-background p-6">
    <Notice :icon="TriangleAlert" :title="t('failure.title')" :detail="error.message || t('failure.detail')" class="max-w-120">
      <Button @click="reload">
        {{ t('failure.reload') }}
      </Button>
    </Notice>
  </main>
</template>
