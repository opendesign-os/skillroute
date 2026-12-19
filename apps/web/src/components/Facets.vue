<script setup lang="ts" generic="F extends string">
import { Badge, Button } from '@skillroute/shadcn'
import { useI18n } from 'vue-i18n'

defineProps<{
  groups: Array<{ field: F; items: Array<{ value: string; count: number; label?: string | null }> }>
  scope: string
  caption: (field: F, value: string, label?: string | null) => string
  active?: (field: F, value: string) => boolean
}>()
const emit = defineEmits<{ select: [field: F, value: string] }>()

const { t, n } = useI18n()
</script>

<template>
  <div class="@container">
    <div class="grid gap-x-6 gap-y-4 @xl:grid-cols-2 @5xl:grid-cols-4">
      <div v-for="group in groups" :key="group.field" class="grid content-start gap-1.5">
        <span class="text-xs text-muted-foreground">{{ t(`${scope}.${group.field}`) }}</span>
        <div class="flex flex-wrap gap-1.5">
          <Button
            v-for="item in group.items"
            :key="item.value"
            :variant="active?.(group.field, item.value) ? 'default' : 'outline'"
            size="xs"
            class="max-w-full rounded-full font-normal"
            :disabled="!item.value"
            @click="emit('select', group.field, item.value)"
          >
            <span class="truncate">{{ caption(group.field, item.value, item.label) }}</span>
            <Badge variant="count">{{ n(item.count, 'integer') }}</Badge>
          </Button>
        </div>
      </div>
    </div>
  </div>
</template>
