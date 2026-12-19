import { Skeleton } from '@skillroute/shadcn'
import { defineAsyncComponent, h } from 'vue'

export { default as Badges } from './Badges.vue'
export const Editor = defineAsyncComponent({ loader: () => import('./Editor.vue'), loadingComponent: () => h(Skeleton, { class: 'm-5 h-64' }) })
export { default as Entity } from './Entity.vue'
export { default as Enum } from './Enum.vue'
export { language } from './markup'
export { default as Monogram } from './Monogram.vue'
export * from './tones'
export { default as Viewer } from './Viewer.vue'
