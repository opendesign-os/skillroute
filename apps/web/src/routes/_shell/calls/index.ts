import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/calls/')({
  staticData: { area: 'governance', page: 'calls' },
})
