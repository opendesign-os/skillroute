import { createHash } from 'node:crypto'
import type { BetterAuthPlugin } from 'better-auth'
import { APIError, createAuthEndpoint, sessionMiddleware } from 'better-auth/api'
import { setSessionCookie } from 'better-auth/cookies'
import { z } from 'zod'
import { grant, membership } from '../clients'
import { env } from '../config'

export const hour = 3600 * 1000

export const tenancy = () =>
  ({
    id: 'tenancy',
    schema: {
      session: {
        fields: {
          tenant: { type: 'string', required: false, input: false },
          actor: { type: 'string', required: false, input: false },
        },
      },
      cursor: {
        fields: {
          position: { type: 'number', bigint: true, required: true },
        },
      },
    },
    endpoints: {
      chooseTenant: createAuthEndpoint('/tenant', { method: 'POST', body: z.object({ tenant: z.string().regex(/^\d+$/) }), use: [sessionMiddleware] }, async (ctx) => {
        const { session, user } = ctx.context.session
        if (session.actor) throw new APIError('FORBIDDEN', { code: 'IMPERSONATING', message: 'An impersonation session keeps its tenant' })
        if (!(await membership(user.id, Number(ctx.body.tenant)))) throw new APIError('FORBIDDEN', { code: 'NOT_A_MEMBER', message: 'The account is not an active member of this tenant' })
        await ctx.context.internalAdapter.updateSession(session.token, { tenant: ctx.body.tenant })
        return ctx.json({ tenant: ctx.body.tenant })
      }),
      impersonate: createAuthEndpoint('/impersonate', { method: 'GET', query: z.object({ grant: z.string().min(1) }) }, async (ctx) => {
        const digest = createHash('sha256').update(ctx.query.grant).digest()
        const identifier = `impersonation:${digest.toString('hex')}`
        const found = await grant(digest)
        const invalid = new APIError('BAD_REQUEST', { code: 'INVALID_GRANT', message: 'The impersonation grant is invalid, expired or already used' })
        if (!found || found.expiresAt.getTime() < Date.now() || (await ctx.context.internalAdapter.findVerificationValue(identifier))) throw invalid
        const ends = new Date(found.createdAt.getTime() + hour)
        await ctx.context.internalAdapter.createVerificationValue({ identifier, value: found.actor, expiresAt: ends })
        const user = await ctx.context.internalAdapter.findUserById(found.account)
        if (!user) throw invalid
        const session = await ctx.context.internalAdapter.createSession(user.id, false, { tenant: String(found.tenant), actor: found.actor, expiresAt: ends })
        await setSessionCookie(ctx, { session, user })
        throw ctx.redirect(`${env.BETTER_AUTH_URL}/`)
      }),
    },
  }) satisfies BetterAuthPlugin
