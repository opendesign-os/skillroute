<script setup lang="ts">
import { Copy } from '@lucide/vue'
import { useCopy } from '@skillroute/composables'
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
    <button
      type="button"
      class="shrink-0 rounded-sm p-0.5 text-muted-foreground opacity-0 transition-opacity outline-none group-hover/uri:opacity-100 hover:text-foreground focus-visible:opacity-100 focus-visible:ring-2 focus-visible:ring-ring/50"
      :aria-label="t('ui.copy')"
      @click="copy(absolute(uri))"
    >
      <Copy class="size-3.5" />
    </button>
  </span>
</template>
