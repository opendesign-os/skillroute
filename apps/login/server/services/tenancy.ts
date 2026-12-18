import { createHash } from 'node:crypto'
import type { BetterAuthPlugin } from 'better-auth'
import { APIError, createAuthEndpoint, getSessionFromCtx, sessionMiddleware } from 'better-auth/api'
import { deleteSessionCookie, expireCookie, setSessionCookie } from 'better-auth/cookies'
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
        const admin = await getSessionFromCtx(ctx)
        const session = await ctx.context.internalAdapter.createSession(user.id, false, { tenant: String(found.tenant), actor: found.actor, expiresAt: ends })
        if (admin?.user.id === found.actor && !admin.session.actor) await ctx.setSignedCookie(ctx.context.createAuthCookie('admin_session').name, admin.session.token, ctx.context.secret, ctx.context.authCookies.sessionToken.attributes)
        await setSessionCookie(ctx, { session, user })
        throw ctx.redirect(`${env.BETTER_AUTH_URL}/`)
      }),
      stopImpersonating: createAuthEndpoint('/impersonate', { method: 'DELETE' }, async (ctx) => {
        const current = await getSessionFromCtx(ctx)
        if (current && !current.session.actor) return ctx.json({ success: true })
        const cookie = ctx.context.createAuthCookie('admin_session')
        const token = await ctx.getSignedCookie(cookie.name, ctx.context.secret)
        const admin = token ? await ctx.context.internalAdapter.findSession(token) : null
        expireCookie(ctx, cookie)
        if (current) await ctx.context.internalAdapter.deleteSession(current.session.token)
        if (admin && admin.session.expiresAt.getTime() > Date.now() && (!current || admin.user.id === current.session.actor)) await setSessionCookie(ctx, admin)
        else deleteSessionCookie(ctx)
        return ctx.json({ success: true })
      }),
    },
  }) satisfies BetterAuthPlugin
