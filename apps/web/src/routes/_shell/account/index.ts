import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/account/')({
  staticData: { page: 'account' },
})
