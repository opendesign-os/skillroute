import { z } from 'zod'

export const Choice = z.enum(['route', 'ambiguous', 'no_route'])
export type Choice = z.infer<typeof Choice>
