import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/settings/')({
  staticData: { page: 'settings' },
})
