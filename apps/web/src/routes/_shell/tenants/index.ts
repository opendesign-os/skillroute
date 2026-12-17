import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/tenants/')({
  staticData: { area: 'admin', page: 'tenants' },
})
