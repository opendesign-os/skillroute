<script setup lang="ts">
import { KeyRound, LogIn } from '@lucide/vue'
import { Button } from '@skillroute/shadcn/components/button'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { useRouter } from '@tanstack/vue-router'
import { useTitle } from '@vueuse/core'
import { onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Logo } from '../components'
import { finish, signin } from '../utils'

const { t } = useI18n()
const router = useRouter()

useTitle(() => `${t('login.title')} · ${t('app.name')}`)

const params = new URLSearchParams(location.search)
const working = ref(params.has('code') || params.has('error'))
const failure = ref('')

onMounted(async () => {
  if (!working.value) return
  try {
    router.history.replace(await finish())
  }
  catch (error) {
    failure.value = error instanceof Error ? error.message : String(error)
    working.value = false
  }
})
</script>

<template>
  <main class="grid min-h-svh place-items-center bg-background p-6">
    <section class="w-full max-w-100 space-y-6 rounded-2xl border bg-card p-8 text-center shadow-xs">
      <Logo class="mx-auto size-8 text-primary" />
      <span class="mx-auto grid size-12 place-items-center rounded-full bg-primary/10 text-primary" aria-hidden="true">
        <KeyRound class="size-5" />
      </span>
      <div class="space-y-1.5">
        <h1 class="text-lg font-semibold tracking-tight">
          {{ t('login.title') }}
        </h1>
        <p class="text-muted-foreground">
          {{ working ? t('login.working') : t('login.detail') }}
        </p>
      </div>
      <p v-if="failure" class="rounded-lg bg-bad/10 px-3 py-2 text-sm text-bad">
        {{ t('login.failed', { reason: failure }) }}
      </p>
      <Button class="w-full" :disabled="working" @click="signin('/')">
        <Spinner v-if="working" />
        <LogIn v-else />
        {{ t('login.button') }}
      </Button>
      <p class="text-xs leading-relaxed text-muted-foreground">
        {{ t('login.note') }}
      </p>
    </section>
  </main>
</template>
