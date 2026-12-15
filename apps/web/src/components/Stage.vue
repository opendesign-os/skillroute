<script setup lang="ts">
import { Graph, Heatmap } from '@unovis/ts'
import { useStyleTag } from '@vueuse/core'

useStyleTag(`
.${Graph.selectors.nodeShape} { filter: url(#glow); }
.${Graph.selectors.nodeGauge} { transform-box: fill-box; transform-origin: center; animation: ripple 2.8s ease-out infinite; }
.${Heatmap.selectors.cell}:hover { filter: brightness(0.95) drop-shadow(0 0 4px color-mix(in oklab, var(--ramp-4) 45%, transparent)); }
@keyframes ripple { 0% { transform: scale(1); opacity: 0.95; } 75% { opacity: 0; } 100% { transform: scale(1.9); opacity: 0; } }
`)

const variables = {
  '--vis-graph-node-label-font-size': '12px',
  '--vis-graph-node-sublabel-font-size': '11px',
  '--vis-graph-node-label-text-color': 'var(--foreground)',
  '--vis-graph-node-sublabel-text-color': 'var(--muted-foreground)',
  '--vis-graph-node-label-background': 'var(--card)',
  '--vis-graph-node-stroke-color': 'var(--card)',
  '--vis-graph-node-selection-color': 'var(--atlas-focus)',
  '--vis-graph-node-greyout-color': 'var(--border)',
  '--vis-graph-node-greyout-opacity': '0.85',
  '--vis-graph-node-side-label-background-stroke-color': 'var(--card)',
  '--vis-graph-node-side-label-background-greyout-color': 'var(--border)',
  '--vis-graph-link-stroke-opacity': '0.6',
  '--vis-graph-link-greyout-opacity': '0.12',
  '--vis-graph-link-dashed-stroke-dasharray': '4 4',
}
</script>

<template>
  <div class="relative h-160 overflow-hidden xl:h-auto xl:min-h-96 xl:flex-1" :style="variables">
    <slot />
  </div>
</template>
