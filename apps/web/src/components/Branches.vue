<script setup lang="ts">
import type { ChartConfig } from '@skillroute/shadcn/components/chart'
import type { Branch } from '../atlas'
import { ChartContainer, ChartTooltip, ChartTooltipContent, componentToString } from '@skillroute/shadcn/components/chart'
import { Graph, GraphLayoutType, GraphNodeShape } from '@unovis/ts'
import { VisGraph, VisSingleContainer } from '@unovis/vue'
import { computed, ref, useTemplateRef, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { defs, sphere, tint, tip } from '../atlas'
import Stage from './Stage.vue'

interface Node {
  id: string
  key: string
  kind: 'root' | 'branch' | 'leaf'
  label: string
  caption: string
  color: string
  size: number
  x: number
  y: number
  from: [number, number]
  parent: string
  tone: string
  count: number
  open: boolean
}

interface Link {
  id: string
  source: string
  target: string
  color: string
  width: number
}

const props = defineProps<{
  root: { id: string; label: string; color: string; meta: string }
  branches: Branch[]
}>()

const emit = defineEmits<{ select: [id: string] }>()

const { t } = useI18n()

const row = 44
const gap = 20
const columns = { branch: 240, leaf: 500 }
const extent: [number, number] = [0.4, 2.2]
const padding = { top: 56, bottom: 56, left: 72, right: 160 }

const closed = ref(new Set<string>())
watch(
  () => props.root.id,
  () => {
    closed.value = new Set()
  },
)

const nodes = computed<Node[]>(() => {
  let cursor = 0
  const blocks = props.branches.map((branch) => {
    const open = !closed.value.has(branch.key)
    const top = cursor
    const height = (open ? branch.items.length : 1) * row
    cursor += height + gap
    return { branch, open, top, height }
  })
  const middle = (cursor - gap) / 2
  return [
    { id: 'root', key: props.root.id, kind: 'root', label: props.root.label, caption: props.root.meta, color: props.root.color, size: 46, x: 0, y: 0, from: [0, 0], parent: '', tone: props.root.color, count: 0, open: true },
    ...blocks.flatMap(({ branch, open, top, height }) => {
      const y = top + height / 2 - middle
      const hub: Node = { id: `branch:${branch.key}`, key: branch.key, kind: 'branch', label: branch.label, caption: '', color: branch.color, size: 34, x: columns.branch, y, from: [0, 0], parent: 'root', tone: branch.color, count: branch.items.length, open }
      const leaves = open
        ? branch.items.map<Node>((item, index) => ({
            id: `leaf:${branch.key}:${item.id}`,
            key: item.id,
            kind: 'leaf',
            label: item.label,
            caption: '',
            color: item.color,
            size: 14,
            x: columns.leaf,
            y: top + index * row + row / 2 - middle,
            from: [columns.branch, y],
            parent: hub.id,
            tone: branch.color,
            count: 0,
            open: false,
          }))
        : []
      return [hub, ...leaves]
    }),
  ]
})

const links = computed<Link[]>(() =>
  nodes.value
    .filter((node) => node.parent)
    .map((node) => ({ id: `${node.parent}>${node.id}`, source: node.parent, target: node.id, color: tint(node.tone, -0.15), width: node.kind === 'branch' ? 1.8 : 1.1 })),
)

const data = computed(() => ({ nodes: nodes.value, links: links.value }))
const svgDefs = computed(() => defs(nodes.value.map((node) => node.color)))

const size = (node: Node) => node.size
const shape = (node: Node) => (node.kind === 'branch' ? GraphNodeShape.Hexagon : GraphNodeShape.Circle)
const fill = (node: Node) => sphere(node.color)
const stroke = (node: Node) => (node.kind === 'leaf' ? 'rgba(255,255,255,0.85)' : '#ffffff')
const ring = (node: Node) => (node.kind === 'root' ? 100 : 0)
const ringColor = (node: Node) => tint(node.color, -0.2)
const icon = (node: Node) => (node.kind === 'branch' ? (node.open ? '−' : '+') : '')
const label = (node: Node) => node.label
const caption = (node: Node) => node.caption
const badges = (node: Node) => (node.kind === 'branch' ? [{ text: String(node.count), color: node.color, radius: 9 }] : [])
const enter = (node: Node) => node.from
const leave = (node: Node) => node.from
const color = (link: Link) => link.color
const width = (link: Link) => link.width
const particle = (link: Link) => (link.width > 1.4 ? 2.4 : 1.8)

const config = computed(() => ({ count: { label: t('atlas.stats.skills'), color: '#a5f3fc' } }) satisfies ChartConfig)
const tooltip = computed(() => componentToString(config.value, ChartTooltipContent, { labelKey: 'label', class: tip }))
const triggers = computed(() => {
  const template = tooltip.value
  return {
    [Graph.selectors.node]: (node: Node) => (node.kind === 'branch' ? template?.({ label: node.label, count: node.count }, 0) : ''),
  }
})

function choose(node: Node) {
  if (node.kind === 'leaf') return emit('select', node.key)
  if (node.kind !== 'branch') return
  const next = new Set(closed.value)
  if (next.has(node.key)) next.delete(node.key)
  else next.add(node.key)
  closed.value = next
}

const events = {
  [Graph.selectors.node]: { click: (node: Node) => choose(node) },
}

const graph = useTemplateRef<{ component?: Graph<Node, Link> }>('graph')
watch(data, () => graph.value?.component?.fitView(800), { flush: 'post' })
</script>

<template>
  <Stage>
    <ChartContainer :config="config" class="absolute inset-0 aspect-auto">
      <VisSingleContainer :data="data" :svg-defs="svgDefs" :duration="800">
        <VisGraph
          ref="graph"
          :layout-type="GraphLayoutType.Precalculated"
          :layout-autofit="false"
          :fit-view-padding="padding"
          :zoom-scale-extent="extent"
          :disable-drag="true"
          :disable-brush="true"
          :link-highlight-on-hover="false"
          :node-size="size"
          :node-shape="shape"
          :node-fill="fill"
          :node-stroke="stroke"
          :node-stroke-width="1.2"
          :node-gauge-value="ring"
          :node-gauge-fill="ringColor"
          :node-icon="icon"
          :node-icon-size="18"
          :node-label="label"
          :node-label-trim-length="32"
          :node-sub-label="caption"
          :node-sub-label-trim-length="40"
          :node-side-labels="badges"
          :node-enter-position="enter"
          :node-enter-scale="0"
          :node-exit-position="leave"
          :node-exit-scale="0"
          :link-stroke="color"
          :link-width="width"
          :link-flow="true"
          :link-flow-particle-speed="48"
          :link-flow-particle-size="particle"
          :link-curvature="1"
          :events="events"
        />
        <ChartTooltip :triggers="triggers" />
      </VisSingleContainer>
    </ChartContainer>
    <p class="pointer-events-none absolute bottom-4 left-5 text-[11px] text-muted-foreground">
      {{ t('atlas.treeNote') }}
    </p>
  </Stage>
</template>
