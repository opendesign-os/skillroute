<script setup lang="ts">
import { FileQuestion } from '@lucide/vue'
import { Notice } from '@skillroute/components'
import { Button } from '@skillroute/shadcn/components/button'
import { Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
</script>

<template>
  <main class="grid min-h-svh place-items-center bg-background p-6">
    <Notice :icon="FileQuestion" :title="t('missing.title')" :description="t('missing.detail')" class="max-w-100">
      <Button as-child>
        <Link to="/">
          {{ t('missing.back') }}
        </Link>
      </Button>
    </Notice>
  </main>
</template>
