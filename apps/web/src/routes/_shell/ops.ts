import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/ops')({
  staticData: { page: 'ops' },
})
