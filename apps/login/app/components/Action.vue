<script setup lang="ts">
import type { NuxtLinkProps } from '#app'
import { Button, Spinner } from '@skillroute/shadcn'

defineProps<{ to?: NuxtLinkProps['to'], pending?: boolean, disabled?: boolean }>()

const look = 'h-9 w-full rounded-full bg-foreground text-background hover:bg-foreground/90'
</script>

<template>
  <Button v-if="to" as-child :class="look">
    <NuxtLink :to="to">
      <slot />
    </NuxtLink>
  </Button>
  <Button v-else type="submit" :disabled="pending || disabled" :class="look">
    <Spinner v-if="pending" />
    <slot />
  </Button>
</template>
