<script setup lang="ts" generic="T extends string">
import type { Component } from 'vue'
import type { Option } from './option'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@skillroute/shadcn/components/select'

defineOptions({ inheritAttrs: false })

withDefaults(defineProps<{ options: Option<T>[]; label?: string; icon?: Component; placeholder?: string; size?: 'sm' | 'default' }>(), {
  label: undefined,
  icon: undefined,
  placeholder: undefined,
  size: 'default',
})

const model = defineModel<T>()
</script>

<template>
  <Select v-model="model">
    <SelectTrigger :size="size" :aria-label="label" v-bind="$attrs">
      <component :is="icon" v-if="icon" />
      <SelectValue :placeholder="placeholder" />
    </SelectTrigger>
    <SelectContent>
      <SelectItem v-for="option in options" :key="option.value" :value="option.value" :disabled="option.disabled">
        {{ option.label }}
        <span v-if="option.hint" class="text-xs text-muted-foreground">{{ option.hint }}</span>
      </SelectItem>
    </SelectContent>
  </Select>
</template>
