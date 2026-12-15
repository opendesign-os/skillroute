<script setup lang="ts">
import { VisDonut, VisSingleContainer } from '@unovis/vue'
import { computed } from 'vue'
import { palette } from './series'

type Arc = { value: number; color: string }

const props = withDefaults(defineProps<{ value: number; color?: string; half?: boolean }>(), { color: palette[0], half: false })

const arcs = computed<Arc[]>(() => {
  const filled = Math.min(1, Math.max(0, props.value))
  return [
    { value: filled, color: props.color },
    { value: 1 - filled, color: 'var(--muted)' },
  ]
})
const value = (arc: Arc) => arc.value
const color = (arc: Arc) => arc.color
</script>

<template>
  <div class="shrink-0 overflow-hidden" :class="half ? 'h-7 w-14' : 'size-10'" aria-hidden="true">
    <VisSingleContainer :data="arcs" :width="half ? 56 : 40" :height="half ? 56 : 40">
      <VisDonut :value="value" :color="color" :arc-width="half ? 7 : 5" :corner-radius="3" :show-background="false" :angle-range="half ? [-Math.PI / 2, Math.PI / 2] : [0, 2 * Math.PI]" />
    </VisSingleContainer>
  </div>
</template>
