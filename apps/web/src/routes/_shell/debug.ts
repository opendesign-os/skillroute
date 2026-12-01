import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/debug')({
  staticData: { area: 'governance', page: 'debug' },
})
