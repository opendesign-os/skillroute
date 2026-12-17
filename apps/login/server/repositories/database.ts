import { sql } from 'drizzle-orm'
import { drizzle } from 'drizzle-orm/node-postgres'
import { env } from '../config'
import * as schema from '../schemas'

export const database = drizzle({ connection: { connectionString: env.DATABASE_URL }, schema })

export async function connect() {
  await database.execute(sql`SELECT 1`)
}
