import { oauthDeviceAuthorization, oauthProvider } from '@better-auth/oauth-provider'
import { getAuthenticatorName, passkey } from '@better-auth/passkey'
import { metrics } from '@opentelemetry/api'
import type { Language } from '@skillroute/i18n'
import { messages } from '@skillroute/i18n'
import { betterAuth } from 'better-auth'
import { drizzleAdapter } from 'better-auth/adapters/drizzle'
import { APIError, createAuthMiddleware, getSessionFromCtx, isAPIError } from 'better-auth/api'
import { emailOTP, jwt, twoFactor, username } from 'better-auth/plugins'
import { eq, like, or } from 'drizzle-orm'
import { impersonating, membership, send } from '../clients'
import { env } from '../config'
import { logger } from '../logger'
import { database, prefer } from '../repositories'
import * as schema from '../schemas'
import { hour, tenancy } from './tenancy'

const restricted = ['/change-password', '/set-password', '/change-email', '/email-otp/request-email-change', '/email-otp/change-email', '/two-factor/', '/passkey/', '/link-social', '/unlink-account']

function reference(session: Record<string, unknown>) {
  if (typeof session.tenant !== 'string') return undefined
  return typeof session.actor === 'string' ? `${session.tenant}:${session.actor}` : session.tenant
}

async function claims(user: { id: string; username?: unknown } | null | undefined, referenceId: string | undefined) {
  if (!user) return {}
  const [tenant, actor] = (referenceId ?? '').split(':')
  if (!tenant) return { preferred_username: user.username }
  const denied = (description: string) => new APIError('FORBIDDEN', { error: 'access_denied', error_description: description })
  if (!(await membership(user.id, Number(tenant)))) throw denied('The account is not an active member of the tenant')
  if (actor && !(await impersonating(user.id, Number(tenant), actor, new Date(Date.now() - hour)))) throw denied('The impersonation has ended')
  return { preferred_username: user.username, tenant, ...(actor ? { act: { sub: actor } } : {}) }
}

const origin = env.BETTER_AUTH_URL

const issuer = `${origin}/auth`

const resources = [origin, `${origin}/api`, `${origin}/mcp`]

const usernames = /^[a-z0-9]+(?:-[a-z0-9]+)*$/

const meter = metrics.getMeter('@skillroute/login')

const attempts = meter.createCounter('skillroute.login.attempts', { unit: '{attempt}', description: 'Login attempts by method' })

const tokens = meter.createCounter('skillroute.tokens.issued', { unit: '{token}', description: 'Tokens issued by the token endpoint' })

const methods: Record<string, string> = {
  '/sign-in/email': 'password',
  '/two-factor/verify-totp': 'password',
  '/two-factor/verify-backup-code': 'password',
  '/passkey/verify-authentication': 'passkey',
  '/callback/:id': 'social',
}

const failure = (returned: unknown) => (isAPIError(returned) && returned.statusCode >= 400 ? (returned.body?.code ?? String(returned.statusCode)) : '_OTHER')

export const locale = (tag: string | null | undefined): Language => (tag?.toLowerCase().startsWith('en') ? 'en-US' : 'zh-CN')

const tag = (headers: Headers | undefined) => headers?.get('cookie')?.match(/(?:^|;\s*)language=([^;]+)/)?.[1] ?? headers?.get('accept-language') ?? undefined

const fill = (text: string, values: Record<string, string>) => text.replace(/\{(\w+)\}/g, (_, key: string) => values[key] ?? '')

const social = (clientId = '', clientSecret = '') => ({ clientId, clientSecret, enabled: Boolean(clientId && clientSecret) })

const socialProviders = { google: social(env.GOOGLE_CLIENT_ID, env.GOOGLE_CLIENT_SECRET), github: social(env.GITHUB_CLIENT_ID, env.GITHUB_CLIENT_SECRET) }

export const providers = (Object.keys(socialProviders) as (keyof typeof socialProviders)[]).filter((name) => socialProviders[name].enabled)

async function suggest(email: string) {
  const base = email.split('@')[0]!.toLowerCase().replace(/[^a-z0-9]+/g, '-').slice(0, 60).replace(/^-+|-+$/g, '') || 'user'
  const { user } = schema
  const rows = await database.select({ username: user.username }).from(user).where(or(eq(user.username, base), like(user.username, `${base}-%`)))
  const taken = new Set(rows.map((row) => row.username))
  let name = base
  for (let index = 2; taken.has(name); index++) name = `${base}-${index}`
  return name
}

export const configure = (scopes: string[]) => betterAuth({
  appName: 'skillroute',
  baseURL: origin,
  secret: env.BETTER_AUTH_SECRET,
  basePath: '/auth/api',
  database: drizzleAdapter(database, { provider: 'pg' }),
  trustedOrigins: [origin],
  disabledPaths: ['/sign-in/email-otp', '/forget-password/email-otp', '/sign-in/username', '/device/token'],
  logger: { log: (level, message, ...args) => logger[level](args.length ? { args } : {}, message) },
  onAPIError: {
    onError: (error) => {
      if (isAPIError(error) && error.statusCode < 500) logger.warn({ status: error.statusCode, code: error.body?.code ?? error.body?.error, detail: error.body?.message ?? error.body?.error_description }, 'auth request refused')
      else logger.error({ err: error }, 'auth request failed')
    },
  },
  socialProviders,
  user: { additionalFields: { language: { type: 'string', required: false, input: false } } },
  databaseHooks: {
    user: {
      create: {
        before: async (user) => {
          const handle = typeof user.username === 'string' ? user.username : await suggest(user.email)
          return { data: { ...user, username: handle, name: user.name || handle } }
        },
      },
    },
    session: {
      create: {
        after: async (session, ctx) => {
          const chosen = tag(ctx?.headers ?? ctx?.request?.headers)
          if (chosen && !session.actor) await prefer(session.userId, locale(chosen))
        },
      },
    },
  },
  hooks: {
    before: createAuthMiddleware(async (ctx) => {
      if (!restricted.some((path) => ctx.path.startsWith(path))) return
      const found = await getSessionFromCtx(ctx)
      if (found?.session.actor) throw new APIError('FORBIDDEN', { code: 'IMPERSONATING', message: 'This change is not allowed while impersonating' })
    }),
    after: createAuthMiddleware(async (ctx) => {
      const { newSession, returned, session } = ctx.context
      const method = methods[ctx.path]
      const challenged = ctx.path === '/sign-in/email' && newSession?.user.twoFactorEnabled
      if (method && !session && !challenged) attempts.add(1, { 'skillroute.login.method': method, ...(newSession ? {} : { 'error.type': failure(returned) }) })
      if (ctx.path === '/oauth2/token' && !isAPIError(returned)) tokens.add(1)
    }),
  },
  emailAndPassword: {
    enabled: true,
    requireEmailVerification: true,
    minPasswordLength: 12,
    revokeSessionsOnPasswordReset: true,
    onExistingUserSignUp: async ({ user }, request) => {
      const mail = messages[locale(tag(request?.headers))].auth.mail.existing
      await send(user.email, mail.subject, fill(mail.body, { link: `${issuer}/reset` }))
    },
  },
  emailVerification: { autoSignInAfterVerification: true },
  rateLimit: {
    enabled: true,
    storage: 'database',
    customRules: { '/sign-in/email': { window: 900, max: 5 } },
  },
  plugins: [
    username({
      minUsernameLength: 1,
      maxUsernameLength: 64,
      usernameValidator: (value) => usernames.test(value),
      displayUsername: false,
      immutableUsername: true,
    }),
    jwt({ jwks: { keyPairConfig: { alg: 'ES256' }, rotationInterval: 30 * 24 * 3600 }, jwt: { issuer } }),
    emailOTP({
      otpLength: 6,
      expiresIn: 600,
      storeOTP: 'hashed',
      sendVerificationOnSignUp: true,
      overrideDefaultEmailVerification: true,
      changeEmail: { enabled: true },
      sendVerificationOTP: async ({ email, otp, type }, ctx) => {
        const mail = messages[locale(tag(ctx?.headers ?? ctx?.request?.headers))].auth.mail
        const kind = type === 'forget-password' ? mail.reset : type === 'change-email' ? mail.change : mail.verify
        await send(email, kind.subject, fill(kind.body, { code: otp, minutes: '10' }))
      },
    }),
    twoFactor(),
    passkey({ registration: { afterVerification: ({ verification }) => ({ name: getAuthenticatorName(verification.registrationInfo?.aaguid) }) } }),
    oauthProvider({
      loginPage: '/auth/signin',
      consentPage: '/auth/consent',
      scopes,
      accessTokenExpiresIn: 600,
      resources,
      enforcePerClientResources: false,
      allowPublicClientPrelogin: true,
      allowInsecureRedirectUri: (url) => url.origin === origin,
      postLogin: {
        page: '/auth/select',
        shouldRedirect: async ({ session, user }) => {
          const tenant = reference(session)?.split(':')[0]
          return !(tenant && (await membership(user.id, Number(tenant))))
        },
        consentReferenceId: ({ session }) => reference(session),
      },
      customAccessTokenClaims: ({ user, referenceId }) => claims(user, referenceId),
      customIdTokenClaims: ({ user }) => ({ preferred_username: user.username }),
    }),
    oauthDeviceAuthorization({ verificationUri: `${issuer}/device` }),
    tenancy(),
  ],
})

export type Auth = ReturnType<typeof configure>
