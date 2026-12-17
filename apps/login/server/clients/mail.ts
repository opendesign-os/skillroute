import { metrics } from '@opentelemetry/api'
import type { Transporter } from 'nodemailer'
import { createTransport } from 'nodemailer'
import { env } from '../config'

const mails = metrics.getMeter('@skillroute/login').createCounter('skillroute.mails.sent', { unit: '{mail}', description: 'Mails handed to the SMTP server' })

let transport: Transporter | undefined

export function send(to: string, subject: string, text: string) {
  transport ??= createTransport(env.SMTP_URL)
  return transport.sendMail({ from: env.SMTP_FROM, to, subject, text }).then(
    () => mails.add(1),
    (error: NodeJS.ErrnoException) => {
      mails.add(1, { 'error.type': error.code ?? '_OTHER' })
      throw error
    },
  )
}
