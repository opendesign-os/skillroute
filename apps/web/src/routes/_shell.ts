import { createFileRoute } from '@tanstack/vue-router'
import { account, signin } from '../utils'

export const Route = createFileRoute('/_shell')({
  beforeLoad: async () => {
    if (account.value) return
    await signin()
    await new Promise(() => {})
  },
})
