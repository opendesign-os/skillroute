<script setup lang="ts">
import type { ErrorComponentProps } from '@tanstack/vue-router'
import { TriangleAlert } from '@lucide/vue'
import { Notice } from '@skillroute/components'
import { reason } from '@skillroute/queries'
import { Button } from '@skillroute/shadcn/components/button'
import { useRouter } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'

const props = defineProps<ErrorComponentProps>()

const { t } = useI18n()
const router = useRouter()

async function retry() {
  await router.invalidate()
  props.reset()
}
</script>

<template>
  <main class="grid min-h-svh place-items-center bg-background p-6">
    <Notice :icon="TriangleAlert" :title="t('failure.title')" :description="reason(error) || t('failure.detail')" class="max-w-120">
      <Button @click="retry">
        {{ t('failure.retry') }}
      </Button>
    </Notice>
  </main>
</template>
