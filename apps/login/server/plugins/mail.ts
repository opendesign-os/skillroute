import type { Language } from '@skillroute/i18n'
import { messages } from '@skillroute/i18n'
import { eq } from 'drizzle-orm'
import type { NodemailerError } from 'nodemailer'
import { deferred, events, latest, member, refused, send, tenant } from '../clients'
import { env } from '../config'
import { logger } from '../logger'
import { database, language } from '../repositories'
import { cursor } from '../schemas'
import { locale } from '../services'

const stream = 'audits'
const lock = 0x617564697473
const actions = ['iam.members.invite', 'iam.requests.approve', 'iam.requests.reject']
const patience = 30 * 60 * 1000
const fill = (text: string, values: Record<string, string>) => text.replace(/\{(\w+)\}/g, (_, key: string) => values[key] ?? '')
const label = (type: string, chosen: Language) => {
  const found = type.split('.').reduce<unknown>((node, part) => (node && typeof node === 'object' ? (node as Record<string, unknown>)[part] : undefined), messages[chosen].request)
  return typeof found === 'string' ? found : type
}

interface Change {
  after?: { email?: string, member_id?: string, type?: string, status?: string, comment?: string | null }
}

interface Mail {
  to: string
  subject: string
  text: string
}

type Event = Awaited<ReturnType<typeof events>>[number]

let stalled: { event: number, since: number } | undefined

async function compose(event: Event): Promise<Mail | undefined> {
  const details = event.details as Change & { change?: Change }
  const after = (details.change ?? details).after ?? {}
  if (event.action === 'iam.members.invite' && after.email && event.nodeId) {
    const inviter = event.memberId ? await member(event.memberId) : undefined
    const { invite } = messages[locale(await language(inviter?.account))].auth.mail
    const values = { tenant: await tenant(event.nodeId), link: `${env.BETTER_AUTH_URL}/auth/signup` }
    return { to: after.email, subject: fill(invite.subject, values), text: fill(invite.body, values) }
  }
  if ((event.action === 'iam.requests.approve' || event.action === 'iam.requests.reject') && after.member_id) {
    const requester = await member(after.member_id)
    if (!requester) return undefined
    const chosen = locale(await language(requester.account))
    const mail = messages[chosen].auth.mail
    const status = after.status === 'approved' ? mail.status.approved : mail.status.rejected
    const values = { type: label(after.type ?? '', chosen), status, comment: after.comment ?? '', link: env.BETTER_AUTH_URL }
    return { to: requester.email, subject: fill(mail.decided.subject, values), text: fill(mail.decided.body, values) }
  }
  return undefined
}

async function deliver(event: number, mail: Mail) {
  try {
    await send(mail.to, mail.subject, mail.text)
    return true
  }
  catch (error) {
    const failure = error as NodemailerError
    const facts = { event, domain: mail.to.slice(mail.to.lastIndexOf('@') + 1), code: failure.code, responseCode: failure.responseCode, command: failure.command }
    if (refused(failure)) {
      logger.warn(facts, 'The mail server refused the mail of a module event, skipping the event')
      return true
    }
    if (!deferred(failure)) {
      logger.error(facts, 'Sending the mail of a module event failed, retrying')
      return false
    }
    if (stalled?.event !== event) stalled = { event, since: Date.now() }
    if (Date.now() - stalled.since < patience) {
      logger.warn(facts, 'The mail server deferred the mail of a module event, retrying')
      return false
    }
    logger.error(facts, 'The mail server kept deferring the mail of a module event for 30 minutes, skipping the event')
    return true
  }
}

async function drain() {
  const [row] = await database.select().from(cursor).where(eq(cursor.id, stream)).limit(1)
  if (!row) {
    await database.insert(cursor).values({ id: stream, position: await latest() }).onConflictDoNothing()
    return
  }
  for (const event of await events(row.position, actions, 50)) {
    const mail = await compose(event)
    if (mail && !(await deliver(event.id, mail))) return
    await database.insert(cursor).values({ id: stream, position: event.id }).onConflictDoUpdate({ target: cursor.id, set: { position: event.id } })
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
