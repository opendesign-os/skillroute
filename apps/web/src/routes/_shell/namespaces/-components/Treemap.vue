<script setup lang="ts">
import type { ChartConfig } from '@skillroute/shadcn'
import type { TreemapNode } from '@unovis/ts'
import { ChartContainer, ChartLegendContent, ChartTooltip, ChartTooltipContent, componentToString } from '@skillroute/shadcn'
import { Treemap } from '@unovis/ts'
import { VisSingleContainer, VisTreemap } from '@unovis/vue'
import { computed } from 'vue'

interface Area {
  key: string
  label: string
  value: number
  group: string
}

const props = withDefaults(
  defineProps<{
    areas: Area[]
    groups: Array<{ key: string; label: string; color: string }>
    format: (value: number) => string
    measure: string
    height?: number
  }>(),
  { height: 240 },
)

const emit = defineEmits<{ select: [key: string] }>()

type Tile = TreemapNode<Area>

const legend = computed(() => Object.fromEntries(props.groups.map((group) => [group.key, { label: group.label, color: group.color }])) satisfies ChartConfig)
const tint = (area: Area | undefined) => props.groups.find((group) => group.key === area?.group)?.color ?? 'var(--chart-muted)'

const layers = [(area: Area) => area.key]
const value = (area: Area) => area.value
const color = (tile: Tile) => tint(tile.data.datum)
const label = (tile: Tile) => tile.data.datum?.label ?? tile.data.key ?? ''

const triggers = () => {
  const template = componentToString({ value: { label: props.measure } } satisfies ChartConfig, ChartTooltipContent, { labelKey: 'label', class: '[&_.justify-between]:gap-5' })
  return { [Treemap.selectors.tile]: (tile: Tile) => template?.({ label: label(tile), value: props.format(tile.value), fill: color(tile) }, 0) }
}
const events = { [Treemap.selectors.tile]: { click: (tile: Tile) => tile.data.datum && emit('select', tile.data.datum.key) } }
const variables = { '--vis-treemap-tile-stroke-color': 'var(--card)', '--vis-treemap-label-font-weight': '500' }
</script>

<template>
  <ChartContainer :config="legend" class="aspect-auto h-auto justify-start" :style="variables">
    <ChartLegendContent vertical-align="top" class="justify-start gap-x-4 pt-0 text-muted-foreground" />
    <VisSingleContainer :data="areas" :height="height">
      <VisTreemap
        :layers="layers"
        :value="value"
        :tile-color="color"
        :tile-label="label"
        :tile-padding="3"
        :tile-border-radius="6"
        :tile-show-html-tooltip="false"
        :tile-label-small-font-size="11"
        :tile-label-medium-font-size="13"
        :tile-label-large-font-size="16"
        :show-tile-click-affordance="true"
        :events="events"
      />
      <ChartTooltip :triggers="triggers()" />
    </VisSingleContainer>
  </ChartContainer>
</template>
