import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/availability')({
  staticData: { area: 'governance', page: 'availability' },
})
