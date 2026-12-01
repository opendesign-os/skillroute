import type { Input } from '@skillroute/schemas'
import { mutationOptions } from '@tanstack/vue-query'
import { invalidate, request } from '../client'

export const channels = {
  move: () =>
    mutationOptions({
      mutationFn: (input: Input<'channels.move'>) => request('channels.move', input),
      onSuccess: invalidate(['skills'], ['versions']),
    }),
  remove: () =>
    mutationOptions({
      mutationFn: (input: Input<'channels.remove'>) => request('channels.remove', input),
      onSuccess: invalidate(['skills'], ['versions']),
    }),
}
