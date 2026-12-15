import { createFileRoute } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/upload')({
  staticData: { area: 'library', page: 'upload', role: 'write' },
})
