import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/upload')({
  staticData: { page: 'upload' },
})
