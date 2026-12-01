<script setup lang="ts">
import { KeyRound, LogIn } from '@lucide/vue'
import { Button } from '@skillroute/shadcn/components/button'
import { useTitle } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import Logo from '../components/Logo.vue'

const { t } = useI18n()

useTitle(() => `${t('login.title')} · ${t('app.name')}`)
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
          {{ t('login.detail') }}
        </p>
      </div>
      <Button class="w-full">
        <LogIn />
        {{ t('login.button') }}
      </Button>
      <p class="text-xs leading-relaxed text-muted-foreground">
        {{ t('login.note') }}
      </p>
    </section>
  </main>
</template>
