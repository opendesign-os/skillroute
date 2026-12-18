import type { Language } from '@skillroute/i18n'
import { messages } from '@skillroute/i18n'
import { eq } from 'drizzle-orm'
import { email, events, send, tenant } from '../clients'
import { env } from '../config'
import { logger } from '../logger'
import { database } from '../repositories'
import { cursor } from '../schemas'

const lock = 0x6f7574626f78
const language: Language = 'zh-CN'
const fill = (text: string, values: Record<string, string>) => text.replace(/\{(\w+)\}/g, (_, key: string) => values[key] ?? '')
const label = (type: string) => {
  const found = type.split('.').reduce<unknown>((node, part) => (node && typeof node === 'object' ? (node as Record<string, unknown>)[part] : undefined), messages[language].request)
  return typeof found === 'string' ? found : type
}

interface Change {
  after?: { email?: string, member_id?: string, type?: string, status?: string, comment?: string | null }
}

async function deliver(action: string, node: number | null, details: Change) {
  const mail = messages[language].auth.mail
  const after = details.after ?? {}
  if (action === 'iam.members.invite' && after.email && node) {
    const values = { tenant: await tenant(node), link: `${env.BETTER_AUTH_URL}/auth/signup` }
    await send(after.email, fill(mail.invite.subject, values), fill(mail.invite.body, values))
  }
  if ((action === 'iam.requests.approve' || action === 'iam.requests.reject') && after.member_id) {
    const recipient = await email(after.member_id)
    const status = after.status === 'approved' ? mail.status.approved : mail.status.rejected
    const values = { type: label(after.type ?? ''), status, comment: after.comment ?? '', link: env.BETTER_AUTH_URL }
    if (recipient) await send(recipient, fill(mail.decided.subject, values), fill(mail.decided.body, values))
  }
}

async function drain() {
  const [row] = await database.select().from(cursor).where(eq(cursor.id, 'outbox')).limit(1)
  let position = row?.position ?? 0
  for (const event of await events(position, 50)) {
    await deliver(event.action, event.nodeId, event.details as Change)
    position = event.id
    await database.insert(cursor).values({ id: 'outbox', position }).onConflictDoUpdate({ target: cursor.id, set: { position } })
  }
}

async function watch() {
  const client = await database.$client.connect()
  try {
    const { rows } = await client.query<{ locked: boolean }>('SELECT pg_try_advisory_lock($1) AS locked', [lock])
    if (!rows[0]?.locked) return false
    for (;;) {
      await drain().catch((error: unknown) => logger.error(error, 'Delivering module events failed'))
      await new Promise((done) => setTimeout(done, 5000))
    }
  }
  finally {
    client.release()
  }
}

export default defineNitroPlugin(() => {
  const start = (): void => {
    watch()
      .then((held) => held || setTimeout(start, 60000))
      .catch((error: unknown) => {
        logger.error(error, 'Watching module events failed')
        setTimeout(start, 60000)
      })
  }
  start()
})
