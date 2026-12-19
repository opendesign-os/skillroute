<script setup lang="ts">
import { Copy } from '@lucide/vue'
import { Entity } from '@skillroute/components'
import { useCopy, useLabel } from '@skillroute/composables'
import { Button } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { useI18n } from 'vue-i18n'
import { absolute, basename, dirname, short } from '../utils'

withDefaults(defineProps<{ uri: string; domain?: string }>(), { domain: undefined })

const { t } = useI18n()
const copy = useCopy()
const display = useLabel()
</script>

<template>
  <span class="group/uri flex max-w-72 min-w-0 items-center gap-1">
    <Link to="/skills/$skill" :params="{ skill: short(uri) }" class="group flex min-w-0 outline-none focus-visible:underline" :title="short(uri)">
      <Entity :name="basename(uri)" :detail="[dirname(uri), domain && display('domain', domain)].filter(Boolean).join(' · ')">
        <slot />
      </Entity>
    </Link>
    <Button variant="ghost" size="icon-xs" class="size-5 self-start text-muted-foreground opacity-0 group-hover/uri:opacity-100 focus-visible:opacity-100" :aria-label="t('ui.copy')" @click="copy(absolute(uri))">
      <Copy class="size-3.5" />
    </Button>
  </span>
</template>
