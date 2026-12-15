import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/namespaces/')({
  staticData: { area: 'admin', page: 'namespaces', role: 'admin' },
})
