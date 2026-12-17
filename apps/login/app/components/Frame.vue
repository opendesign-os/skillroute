<script setup lang="ts">
import type { Component } from 'vue'
import { Languages } from '@lucide/vue'
import { Logo } from '@skillroute/components'

const props = defineProps<{ title: string, detail?: string, icon?: Component, tone?: 'gray' | 'green' | 'orange', notice?: boolean, wide?: boolean }>()

const tones = {
  gray: 'bg-tone-gray text-tone-gray-foreground',
  green: 'bg-tone-green text-tone-green-foreground',
  orange: 'bg-tone-orange text-tone-orange-foreground',
}

const { t, locale, setLocale } = useI18n()

useHead({ title: () => props.title })
</script>

<template>
  <main class="flex min-h-svh flex-col items-center justify-center gap-4 bg-linear-to-br from-card to-background p-4 text-foreground sm:p-6">
    <article class="w-full overflow-hidden rounded-md border bg-background shadow-2xl shadow-black/50" :class="wide ? 'max-w-2xl' : 'max-w-sm'">
      <header class="flex h-12 items-center justify-between border-b px-5">
        <span class="flex items-center gap-2 text-sm font-semibold tracking-tight">
          <Logo class="size-5 text-primary" />
          skillroute
        </span>
        <slot name="action">
          <Help />
        </slot>
      </header>
      <div class="flex flex-col gap-6 p-6">
        <div class="flex flex-col gap-4">
          <span v-if="icon" class="flex size-10 items-center justify-center rounded-xl" :class="tones[tone ?? 'gray']">
            <component :is="icon" class="size-5" />
          </span>
          <div class="flex flex-col gap-1.5">
            <h1 class="text-xl font-semibold tracking-tight">
              {{ title }}
            </h1>
            <p v-if="detail" class="text-xs text-muted-foreground">
              {{ detail }}
            </p>
          </div>
        </div>
        <slot />
      </div>
      <footer v-if="notice" class="border-t bg-muted/30 px-6 py-3 text-xs text-muted-foreground">
        {{ t('auth.footer') }}
      </footer>
    </article>
    <button type="button" class="flex items-center gap-1.5 text-xs text-muted-foreground hover:text-foreground" @click="setLocale(locale === 'zh-CN' ? 'en-US' : 'zh-CN')">
      <Languages class="size-3.5" />
      {{ t('auth.language') }}
    </button>
  </main>
</template>
