<script setup lang="ts" generic="T extends string">
import type { Option } from './option'
import { Badge } from '@skillroute/shadcn/components/badge'
import { Tabs, TabsList, TabsTrigger } from '@skillroute/shadcn/components/tabs'
import { useI18n } from 'vue-i18n'

defineProps<{ options: (Option<T> & { count: number })[] }>()

const model = defineModel<T>({ required: true })

const { n } = useI18n()
</script>

<template>
  <Tabs :model-value="model" @update:model-value="(value) => (model = value as T)">
    <TabsList class="h-8">
      <TabsTrigger v-for="option in options" :key="option.value" :value="option.value" :disabled="option.disabled" class="px-2.5 text-xs">
        {{ option.label }}
        <Badge variant="count">{{ n(option.count, 'integer') }}</Badge>
      </TabsTrigger>
    </TabsList>
  </Tabs>
</template>
