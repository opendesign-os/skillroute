import { metrics } from '@opentelemetry/api'
import type { NodemailerError, Transporter } from 'nodemailer'
import { createTransport } from 'nodemailer'
import { env } from '../config'

const mails = metrics.getMeter('@skillroute/login').createCounter('skillroute.mails.sent', { unit: '{mail}', description: 'Mails handed to the SMTP server' })

let transport: Transporter | undefined

export function send(to: string, subject: string, text: string) {
  transport ??= createTransport(env.SMTP_URL)
  return transport.sendMail({ from: env.SMTP_FROM, to, subject, text }).then(
    () => mails.add(1),
    (error: NodemailerError) => {
      mails.add(1, { 'error.type': error.code ?? '_OTHER' })
      throw error
    },
  )
}

const answered = (error: NodemailerError) => error.command === 'RCPT TO' || error.command === 'DATA'

export const refused = (error: NodemailerError) => (error.permanent === undefined ? error.code === 'EENVELOPE' || error.code === 'EMESSAGE' : error.permanent && answered(error))

export const deferred = (error: NodemailerError) => error.permanent === false && answered(error)
