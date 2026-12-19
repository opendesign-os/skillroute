<script setup lang="ts">
import type { Bar } from './series'
import { ChartContainer } from '@skillroute/shadcn'
import { DONUT_HALF_ANGLE_RANGE_TOP } from '@unovis/ts'
import { VisDonut, VisSingleContainer } from '@unovis/vue'
import { useParts } from './series'

const props = defineProps<{ parts: Array<Bar & { color: string }> }>()

const { share } = useParts(() => props.parts)

const value = (part: Bar) => part.value ?? 0
const color = (part: Bar & { color: string }) => part.color
</script>

<template>
  <ChartContainer :config="{}" class="aspect-auto" aria-hidden="true">
    <VisSingleContainer :data="parts">
      <VisDonut :value="value" :color="color" :angle-range="DONUT_HALF_ANGLE_RANGE_TOP" :arc-width="10" :pad-angle="0.03" :corner-radius="3" :central-label="share(parts[0])" :central-sub-label="parts[0]?.label" />
    </VisSingleContainer>
  </ChartContainer>
</template>
