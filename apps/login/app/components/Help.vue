<script setup lang="ts">
import { Popover, PopoverContent, PopoverTrigger } from '@skillroute/shadcn'

const { t } = useI18n()
const route = useRoute()
</script>

<template>
  <Popover>
    <PopoverTrigger class="text-xs text-muted-foreground hover:text-foreground">
      {{ t('auth.help.title') }}
    </PopoverTrigger>
    <PopoverContent align="end" class="flex w-72 flex-col gap-3 text-xs">
      <section class="flex flex-col gap-1">
        <h2 class="font-medium">
          {{ t('auth.help.password.title') }}
        </h2>
        <p class="text-muted-foreground">
          {{ t('auth.help.password.detail') }}
          <NuxtLink :to="{ path: '/reset', query: route.query }" class="font-medium text-foreground underline-offset-4 hover:underline">
            {{ t('auth.help.password.link') }}
          </NuxtLink>
        </p>
      </section>
      <section class="flex flex-col gap-1">
        <h2 class="font-medium">
          {{ t('auth.help.mail.title') }}
        </h2>
        <p class="text-muted-foreground">
          {{ t('auth.help.mail.detail') }}
        </p>
      </section>
      <section class="flex flex-col gap-1">
        <h2 class="font-medium">
          {{ t('auth.help.other.title') }}
        </h2>
        <p class="text-muted-foreground">
          {{ t('auth.help.other.detail') }}
        </p>
      </section>
    </PopoverContent>
  </Popover>
</template>
