import { invalidate } from '@skillroute/queries'

export const refresh = invalidate(['skills'], ['events'], ['reviews'])
