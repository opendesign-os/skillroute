import { and, asc, eq, gt } from 'drizzle-orm'
import { alias, bigint, boolean, customType, jsonb, pgTable, text, timestamp, uuid } from 'drizzle-orm/pg-core'
import { database } from '../repositories'

const bytea = customType<{ data: Buffer }>({ dataType: () => 'bytea' })

const nodes = pgTable('nodes', {
  id: bigint('id', { mode: 'number' }).primaryKey(),
  name: text('name').notNull(),
})

const members = pgTable('members', {
  id: uuid('id').primaryKey(),
  tenantId: bigint('tenant_id', { mode: 'number' }).notNull(),
  accountId: text('account_id'),
  email: text('email').notNull(),
  status: text('status').notNull(),
})

const impersonations = pgTable('impersonations', {
  digest: bytea('digest').notNull(),
  memberId: uuid('member_id').notNull(),
  actorId: uuid('actor_id').notNull(),
  createdAt: timestamp('created_at', { withTimezone: true }).notNull(),
  expiresAt: timestamp('expires_at', { withTimezone: true }).notNull(),
})

const registry = pgTable('registry', {
  id: boolean('id').primaryKey(),
  document: jsonb('document').notNull(),
})

const outbox = pgTable('outbox', {
  id: bigint('id', { mode: 'number' }).primaryKey(),
  action: text('action').notNull(),
  nodeId: bigint('node_id', { mode: 'number' }),
  details: jsonb('details').notNull(),
})

export interface Document {
  scopes: { name: string }[]
  clients: { id: string; public: boolean; scopes: string[] }[]
}

export async function document() {
  const [row] = await database.select({ document: registry.document }).from(registry).limit(1)
  return row?.document as Document | undefined
}

export async function membership(account: string, tenant: number) {
  const [row] = await database
    .select({ id: members.id })
    .from(members)
    .where(and(eq(members.accountId, account), eq(members.tenantId, tenant), eq(members.status, 'active')))
    .limit(1)
  return row?.id
}

export async function grant(digest: Buffer) {
  const [row] = await database.select().from(impersonations).where(eq(impersonations.digest, digest)).limit(1)
  if (!row) return undefined
  const [member] = await database.select().from(members).where(eq(members.id, row.memberId)).limit(1)
  const [actor] = await database.select().from(members).where(eq(members.id, row.actorId)).limit(1)
  if (!member?.accountId || !actor?.accountId) return undefined
  return { account: member.accountId, tenant: member.tenantId, actor: actor.accountId, createdAt: row.createdAt, expiresAt: row.expiresAt }
}

export async function impersonating(account: string, tenant: number, actor: string, since: Date) {
  const actors = alias(members, 'actors')
  const [row] = await database
    .select({ id: impersonations.memberId })
    .from(impersonations)
    .innerJoin(members, eq(members.id, impersonations.memberId))
    .innerJoin(actors, eq(actors.id, impersonations.actorId))
    .where(and(eq(members.accountId, account), eq(members.tenantId, tenant), eq(actors.accountId, actor), gt(impersonations.createdAt, since)))
    .limit(1)
  return Boolean(row)
}

export async function events(after: number, limit: number) {
  return database.select().from(outbox).where(gt(outbox.id, after)).orderBy(asc(outbox.id)).limit(limit)
}

export async function tenant(id: number) {
  const [row] = await database.select({ name: nodes.name }).from(nodes).where(eq(nodes.id, id)).limit(1)
  return row?.name ?? ''
}

export async function email(member: string) {
  const [row] = await database.select({ email: members.email }).from(members).where(eq(members.id, member)).limit(1)
  return row?.email
}
