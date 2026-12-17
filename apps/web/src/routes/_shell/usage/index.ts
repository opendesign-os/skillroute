import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/usage/')({
  staticData: { area: 'governance', page: 'usage' },
})
