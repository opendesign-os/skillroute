<script setup lang="ts">
import type { ChartConfig } from '@skillroute/shadcn/components/chart'
import type { Dot, Group, Line, Point } from '../utils'
import { Maximize, Minus, Plus } from '@lucide/vue'
import { ChartContainer, ChartTooltip, ChartTooltipContent, componentToString } from '@skillroute/shadcn/components/chart'
import { Graph, GraphLayoutType, GraphLinkStyle } from '@unovis/ts'
import { VisGraph, VisSingleContainer } from '@unovis/vue'
import { useTimeoutFn } from '@vueuse/core'
import { computed, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { alpha, defs, radial, sphere, tint, tip } from '../utils'
import Stage from './Stage.vue'

interface Node {
  id: string
  key: string
  kind: 'core' | 'group' | 'skill'
  label: string
  color: string
  size: number
  x: number
  y: number
  heat?: number
  count?: number
  ring: boolean
  faded: boolean
  labeled: boolean
}

interface Link {
  id: string
  source: string
  target: string
  color: string
  width: number
  flow: boolean
  speed: number
  dashed: boolean
  curve: number
}

const props = defineProps<{
  dots: Dot[]
  lines: Line[]
  groups: Group[]
  mode: 'clusters' | 'graph'
  selected: string
  core: string
  legend: Array<{ label: string; color: string; dashed: boolean }>
}>()

const emit = defineEmits<{ select: [id: string] }>()

const { t } = useI18n()

const spread = 3.4
const gold = '#f5c26b'
const extent: [number, number] = [0.4, 1.6]
const ids = {
  group: (key: string) => `group:${key}`,
  skill: (id: string) => `skill:${id}`,
}

const layout = computed(() =>
  radial(props.groups.map((group) => ({ key: group.key, members: props.dots.filter((dot) => dot.group === group.key).sort((a, b) => b.heat - a.heat).map((dot) => dot.id) }))),
)
const place = (point?: Point) => ({ x: (point?.x ?? 0) * spread, y: (point?.y ?? 0) * spread })

const touching = (line: Line) => line.source === props.selected || line.target === props.selected
const related = computed(() => new Set(props.lines.filter(touching).flatMap((line) => [line.source, line.target])))
const linked = computed(() => new Set(props.lines.flatMap((line) => [line.source, line.target])))
const hot = computed(() => new Set(props.groups.map((group) => props.dots.filter((dot) => dot.group === group.key).sort((a, b) => b.heat - a.heat)[0]?.id)))
const focused = computed(() => props.dots.find((dot) => dot.id === props.selected))
const groupOf = (key: string) => props.groups.find((group) => group.key === key)

const nodes = computed<Node[]>(() => {
  const graph = props.mode === 'graph'
  return [
    ...props.dots.map((dot) => ({
      id: ids.skill(dot.id),
      key: dot.id,
      kind: 'skill' as const,
      label: dot.label,
      color: dot.color,
      size: dot.id === props.selected ? Math.max(dot.size * 1.9, 26) : dot.size * 1.9,
      heat: dot.heat,
      ...place(layout.value.points.get(dot.id)),
      ring: dot.id === props.selected,
      faded: dot.dim || (graph && !linked.value.has(dot.id)),
      labeled: hot.value.has(dot.id) || dot.id === props.selected || related.value.has(dot.id),
    })),
    ...props.groups.map((group) => ({
      id: ids.group(group.key),
      key: group.key,
      kind: 'group' as const,
      label: group.label,
      color: group.color,
      size: 22 + Math.sqrt(group.count) * 4.5,
      count: group.count,
      ...place(layout.value.centers.get(group.key)),
      ring: false,
      faded: false,
      labeled: true,
    })),
    { id: 'core', key: '', kind: 'core' as const, label: props.core, color: gold, size: 54, ...place(), ring: true, faded: false, labeled: true },
  ]
})

const links = computed<Link[]>(() => {
  const graph = props.mode === 'graph'
  const relations = new Map(
    (graph ? props.lines : props.lines.filter(touching)).map((line) => [
      `${line.kind}:${line.source}>${line.target}`,
      { source: ids.skill(line.source), target: ids.skill(line.target), color: line.color, width: 1.3, flow: true, speed: 54, dashed: line.kind === 'duplicates' || line.kind === 'rivals', curve: 0.45 },
    ]),
  )
  return [
    ...props.groups.map((group) => ({ id: `spoke:${group.key}`, source: 'core', target: ids.group(group.key), color: graph ? alpha('#f59e0b', 0.18) : '#f59e0b', width: 1.6, flow: !graph, speed: 42, dashed: false, curve: 0 })),
    ...props.dots.map((dot) => ({ id: `branch:${dot.id}`, source: ids.group(dot.group), target: ids.skill(dot.id), color: alpha(tint(dot.color, -0.25), graph ? 0.18 : 0.6), width: 0.8, flow: false, speed: 0, dashed: false, curve: 0 })),
    ...[...relations].map(([id, link]) => ({ id, ...link })),
  ]
})

const data = computed(() => ({ nodes: nodes.value, links: links.value }))
const svgDefs = computed(() => defs([gold, ...props.groups.map((group) => group.color)]))

const size = (node: Node) => node.size
const fill = (node: Node) => sphere(node.color)
const stroke = (node: Node) => (node.kind === 'skill' ? 'rgba(255,255,255,0.85)' : '#ffffff')
const ring = (node: Node) => (node.ring ? 100 : 0)
const ringColor = (node: Node) => (node.kind === 'core' ? '#f59e0b' : '#06b6d4')
const label = (node: Node) => (node.labeled ? node.label : '')
const badges = (node: Node) => (node.kind === 'group' ? [{ text: String(node.count), color: node.color, radius: 9 }] : [])
const faded = (node: Node) => node.faded
const origin = (): [number, number] => [0, 0]
const color = (link: Link) => link.color
const width = (link: Link) => link.width
const style = (link: Link) => (link.dashed ? GraphLinkStyle.Dashed : GraphLinkStyle.Solid)
const flowing = (link: Link) => link.flow
const speed = (link: Link) => link.speed
const particle = (link: Link) => (link.width > 1.4 ? 2.4 : 2)
const bend = (link: Link) => link.curve

const config = computed(
  () =>
    ({
      group: { label: t('atlas.stats.groups') },
      heat: { label: t('atlas.routed'), color: '#f59e0b' },
      count: { label: t('atlas.stats.skills'), color: '#a5f3fc' },
    }) satisfies ChartConfig,
)
const tooltip = computed(() => componentToString(config.value, ChartTooltipContent, { labelKey: 'label', class: tip }))
const triggers = computed(() => {
  const template = tooltip.value
  return {
    [Graph.selectors.node]: (node: Node) => {
      const dot = props.dots.find((item) => item.id === node.key)
      if (node.kind === 'skill' && dot) return template?.({ label: node.key, group: groupOf(dot.group)?.label, heat: node.heat, fill: node.color }, 0)
      if (node.kind === 'group') return template?.({ label: node.label, count: node.count }, 0)
      return ''
    },
  }
})

const graph = useTemplateRef<{ component?: Graph<Node, Link> }>('graph')
const overview = () => graph.value?.component?.fitView(900)
const sector = (key: string) => [ids.group(key), ...props.dots.filter((dot) => dot.group === key).map((dot) => ids.skill(dot.id))]
const aim = () => {
  if (!focused.value) return overview()
  graph.value?.component?.fitView(900, ['core', ...sector(focused.value.group), ...[...related.value].map(ids.skill)])
}

function choose(node: Node) {
  if (node.kind === 'skill') return emit('select', node.key)
  if (node.kind === 'group') return graph.value?.component?.fitView(900, sector(node.key))
  emit('select', '')
  overview()
}

const events = {
  [Graph.selectors.node]: { click: (node: Node) => choose(node) },
  [Graph.selectors.background]: { click: () => emit('select', '') },
}

watch(() => props.selected, aim, { flush: 'post' })
useTimeoutFn(() => focused.value && aim(), 1100)
</script>

<template>
  <Stage>
    <ChartContainer :config="config" class="absolute inset-0 aspect-auto">
      <VisSingleContainer :data="data" :svg-defs="svgDefs" :duration="900">
        <VisGraph
          ref="graph"
          :layout-type="GraphLayoutType.Precalculated"
          :layout-autofit="false"
          :fit-view-padding="56"
          :zoom-scale-extent="extent"
          :disable-drag="true"
          :disable-brush="true"
          :link-highlight-on-hover="false"
          :node-size="size"
          :node-fill="fill"
          :node-stroke="stroke"
          :node-stroke-width="1.2"
          :node-gauge-value="ring"
          :node-gauge-fill="ringColor"
          :node-label="label"
          :node-label-trim-length="22"
          :node-side-labels="badges"
          :node-disabled="faded"
          :node-enter-position="origin"
          :node-enter-scale="0"
          :node-exit-scale="0"
          :selected-node-id="focused ? ids.skill(focused.id) : undefined"
          :link-stroke="color"
          :link-width="width"
          :link-style="style"
          :link-flow="flowing"
          :link-flow-particle-speed="speed"
          :link-flow-particle-size="particle"
          :link-curvature="bend"
          :events="events"
        />
        <ChartTooltip :triggers="triggers" />
      </VisSingleContainer>
    </ChartContainer>
    <ul class="pointer-events-none absolute right-4 bottom-4 flex max-w-[60%] flex-wrap items-center justify-end gap-x-4 gap-y-1.5 text-[11px] text-muted-foreground">
      <li v-for="item in legend" :key="item.label" class="flex items-center gap-1.5">
        <span class="w-4 border-t-2" :class="item.dashed && 'border-dashed'" :style="{ borderColor: item.color }" aria-hidden="true" />
        {{ item.label }}
      </li>
    </ul>
    <div class="absolute bottom-3 left-3 flex flex-col overflow-hidden rounded-lg border bg-card text-muted-foreground shadow-xs">
      <button type="button" class="grid size-8 place-items-center transition-colors hover:bg-muted hover:text-foreground" :aria-label="t('atlas.zoomIn')" @click="graph?.component?.zoomIn(0.4)">
        <Plus class="size-4" />
      </button>
      <button type="button" class="grid size-8 place-items-center border-t transition-colors hover:bg-muted hover:text-foreground" :aria-label="t('atlas.zoomOut')" @click="graph?.component?.zoomOut(0.3)">
        <Minus class="size-4" />
      </button>
      <button type="button" class="grid size-8 place-items-center border-t transition-colors hover:bg-muted hover:text-foreground" :aria-label="t('atlas.fit')" @click="overview">
        <Maximize class="size-3.5" />
      </button>
    </div>
    <p class="pointer-events-none absolute bottom-4 left-15 text-[11px] text-muted-foreground">
      {{ t('atlas.hint') }}
    </p>
  </Stage>
</template>
