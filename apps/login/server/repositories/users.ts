import { and, eq, isNull, ne, or } from 'drizzle-orm'
import { user } from '../schemas'
import { database } from './database'

export async function language(id: string | null | undefined) {
  if (!id) return undefined
  const [row] = await database.select({ language: user.language }).from(user).where(eq(user.id, id)).limit(1)
  return row?.language ?? undefined
}

export async function prefer(id: string, value: string) {
  await database.update(user).set({ language: value }).where(and(eq(user.id, id), or(isNull(user.language), ne(user.language, value))))
}
