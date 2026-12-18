<script setup lang="ts">
import { Copy } from '@lucide/vue'
import { useCopy } from '@skillroute/composables'
import { Button } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import { absolute, short } from '../utils'

withDefaults(defineProps<{ uri: string; link?: boolean }>(), { link: true })

const { t } = useI18n()
const copy = useCopy()
</script>

<template>
  <span class="group/uri inline-flex min-w-0 items-center gap-1">
    <Link v-if="link" to="/skills/$skill" :params="{ skill: short(uri) }" class="truncate font-medium hover:underline">
      {{ short(uri) }}
    </Link>
    <span v-else class="truncate font-medium">{{ short(uri) }}</span>
    <Button variant="ghost" size="icon-xs" class="size-5 text-muted-foreground opacity-0 group-hover/uri:opacity-100 focus-visible:opacity-100" :aria-label="t('ui.copy')" @click="copy(absolute(uri))">
      <Copy class="size-3.5" />
    </Button>
  </span>
</template>
