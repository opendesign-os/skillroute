import type { Input } from '@skillroute/schemas'
import { mutationOptions } from '@tanstack/vue-query'
import { invalidate, request } from '../client'

export const uploads = {
  create: () =>
    mutationOptions({
      mutationFn: (input: Input<'uploads.create'>) => request('uploads.create', input),
      onSuccess: invalidate(['skills'], ['versions'], ['reviews']),
    }),
}
