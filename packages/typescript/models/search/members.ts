import { z } from 'zod'
import { Member } from '../ingest'

export const MembersSearch = z.object({
  tab: Member.shape.status.or(z.literal('all')).default('active').catch('active'),
  q: z.string().default('').catch(''),
})

export const GroupsSearch = z.object({
  group: z.number().int().nonnegative().default(0).catch(0),
})

export const TenantsSearch = z.object({
  tenant: z.number().int().nonnegative().default(0).catch(0),
})
