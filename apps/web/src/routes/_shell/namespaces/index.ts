import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/namespaces/')({
  staticData: { page: 'namespaces' },
})
