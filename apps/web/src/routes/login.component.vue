<script setup lang="ts">
import { Logo } from '@skillroute/components'
import { Button, Spinner } from '@skillroute/shadcn'
import { useRouter } from '@tanstack/vue-router'
import { useTitle } from '@vueuse/core'
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { finish, signin } from '../utils'

const { t } = useI18n()
const router = useRouter()
const failure = ref('')

useTitle(() => t('app.name'))

onMounted(async () => {
  const params = new URLSearchParams(location.search)
  if (!params.has('code') && !params.has('error')) return signin('/')
  try {
    router.history.replace(await finish())
  }
  catch (error) {
    failure.value = error instanceof Error ? error.message : String(error)
  }
})
</script>

<template>
  <main class="grid min-h-svh place-items-center bg-background p-6">
    <section class="flex w-full max-w-sm flex-col items-center gap-4 text-center">
      <Logo class="size-8 text-primary" />
      <template v-if="failure">
        <p class="rounded-lg bg-bad/10 px-3 py-2 text-sm text-bad">
          {{ t('login.failed', { reason: failure }) }}
        </p>
        <Button @click="signin('/')">
          {{ t('ui.retry') }}
        </Button>
      </template>
      <p v-else class="flex items-center gap-2 text-muted-foreground">
        <Spinner />
        {{ t('login.working') }}
      </p>
    </section>
  </main>
</template>
