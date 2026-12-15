import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/namespaces/$namespace')({
  staticData: { area: 'admin', page: 'namespace', role: 'admin' },
})
