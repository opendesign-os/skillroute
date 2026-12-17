import { migrate } from 'drizzle-orm/node-postgres/migrator'
import { connect, database } from './repositories'

async function main() {
  await connect()
  await migrate(database, { migrationsFolder: 'migrations' })
  await database.$client.end()
  console.log('Database is up to date')
}

main().catch((error: unknown) => {
  console.error(error)
  process.exit(1)
})
