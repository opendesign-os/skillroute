import { defineAsyncComponent } from 'vue'

export const Chart = defineAsyncComponent(() => import('./Chart.vue'))
export { default as Delta } from './Delta.vue'
export const Donut = defineAsyncComponent(() => import('./Donut.vue'))
export const Heatmap = defineAsyncComponent(() => import('./Heatmap.vue'))
export const Metric = defineAsyncComponent(() => import('./Metric.vue'))
export * from './series'
export const Spark = defineAsyncComponent(() => import('./Spark.vue'))
export const Strip = defineAsyncComponent(() => import('./Strip.vue'))
export const Ticker = defineAsyncComponent(() => import('./Ticker.vue'))
