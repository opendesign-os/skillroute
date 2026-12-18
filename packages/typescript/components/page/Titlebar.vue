<script setup lang="ts">
import { X } from '@lucide/vue'
import { Button, DialogClose, DialogDescription, DialogTitle } from '@skillroute/shadcn'
import { useI18n } from 'vue-i18n'

withDefaults(defineProps<{ title?: string; description?: string }>(), { title: '', description: '' })

const { t } = useI18n()
</script>

<template>
  <header class="flex items-center gap-3 border-b px-5 py-4">
    <div class="grid min-w-0 flex-1 gap-1">
      <DialogTitle class="flex min-w-0 items-center gap-2 truncate text-[15px] leading-6 font-semibold">
        <slot name="title">
          {{ title }}
        </slot>
      </DialogTitle>
      <DialogDescription v-if="description || $slots.description" class="truncate text-xs">
        <slot name="description">
          {{ description }}
        </slot>
      </DialogDescription>
    </div>
    <div class="flex shrink-0 items-center gap-1">
      <slot name="actions" />
      <DialogClose as-child>
        <Button variant="ghost" size="icon-sm" class="text-muted-foreground" :aria-label="t('ui.close')" :title="t('ui.close')">
          <X />
        </Button>
      </DialogClose>
    </div>
  </header>
</template>
