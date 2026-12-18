import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/debug')({
  staticData: { page: 'debug' },
})
