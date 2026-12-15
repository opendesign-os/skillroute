import { defineAsyncComponent } from 'vue'

export const Chart = defineAsyncComponent(() => import('./Chart.vue'))
export { default as Delta } from './Delta.vue'
export const Metric = defineAsyncComponent(() => import('./Metric.vue'))
export * from './series'
export const Sparkline = defineAsyncComponent(() => import('./Sparkline.vue'))
export const Split = defineAsyncComponent(() => import('./Split.vue'))
export const Strip = defineAsyncComponent(() => import('./Strip.vue'))
