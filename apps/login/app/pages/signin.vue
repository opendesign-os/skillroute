<script setup lang="ts">
import { Clock, ShieldCheck } from '@lucide/vue'
import { Field, FieldDescription, FieldError, FieldLabel, Input } from '@skillroute/shadcn'
import { useCountdown } from '@vueuse/core'

const { t } = useI18n()
const route = useRoute()
const reason = useReason()
const { pending, failure, run } = useRequest()
const email = useState('email', () => '')
const password = ref('')
const code = ref('')
const step = ref<'email' | 'sso' | 'password' | 'limited' | 'totp' | 'recovery'>('email')
const fallback = ref(false)
const pause = useCountdown(0, {
  onComplete: () => {
    if (step.value === 'limited') step.value = 'password'
  },
})
const minutes = computed(() => Math.ceil(pause.remaining.value / 60))

if (typeof route.query.error === 'string') failure.value = reason({ code: route.query.error.toUpperCase() })

function choose(next: typeof step.value) {
  failure.value = ''
  code.value = ''
  step.value = next
}

async function submit() {
  if (step.value !== 'password') {
    fallback.value = step.value === 'sso'
    return choose('password')
  }
  let retry = 0
  const { data, error } = await run(() =>
    auth.signIn.email(
      { email: email.value, password: password.value },
      {
        onError: ({ response }) => {
          retry = Number(response.headers.get('X-Retry-After'))
        },
      },
    ),
  )
  if (data && 'twoFactorRedirect' in data) return choose('totp')
  if (!error) return proceed(data)
  if (error.status === 429) {
    step.value = 'limited'
    return pause.start(retry || 900)
  }
  if (error.code === 'EMAIL_NOT_VERIFIED') {
    await auth.emailOtp.sendVerificationOtp({ email: email.value, type: 'email-verification' })
    return navigateTo({ path: '/verify', query: route.query })
  }
}

async function verify() {
  const { data, error } = await run(() => (step.value === 'totp' ? auth.twoFactor.verifyTotp({ code: code.value }) : auth.twoFactor.verifyBackupCode({ code: code.value })))
  if (!error) return proceed(data)
  code.value = ''
}

async function authenticate() {
  const { data, error } = await run(() => auth.signIn.passkey())
  if (!error) proceed(data)
}
</script>

<template>
  <Frame v-if="step === 'limited'" :icon="Clock" tone="orange" :title="t('auth.limited.title')" :detail="t('auth.limited.detail', { n: minutes }, minutes)">
    <div class="flex flex-col gap-3">
      <Action :to="{ path: '/reset', query: route.query }">
        {{ t('auth.limited.reset') }}
      </Action>
      <p class="text-center text-xs text-muted-foreground">
        <span class="tabular-nums">{{ t('auth.limited.retry', { time: clock(pause.remaining.value) }) }}</span>
        ·
        <button type="button" class="font-medium text-foreground underline-offset-4 hover:underline" @click="choose('email')">
          {{ t('auth.back') }}
        </button>
      </p>
    </div>
  </Frame>
  <Frame v-else-if="step === 'totp' || step === 'recovery'" :icon="ShieldCheck" :title="t('auth.factor.title')" :detail="step === 'totp' ? t('auth.factor.detail') : t('auth.factor.recovery.detail')">
    <form class="flex flex-col gap-6" @submit.prevent="verify">
      <Code v-if="step === 'totp'" v-model="code" @complete="verify" />
      <Field v-else class="gap-2">
        <FieldLabel for="recovery" class="text-xs">
          {{ t('auth.factor.recovery.label') }}
        </FieldLabel>
        <Input id="recovery" v-model="code" class="h-9 font-mono" autocomplete="one-time-code" spellcheck="false" autofocus required />
      </Field>
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <div class="flex flex-col gap-3">
        <Action :pending="pending" :disabled="step === 'totp' ? code.length < 6 : !code">
          {{ t('auth.factor.submit') }}
        </Action>
        <div class="flex flex-col items-center gap-2">
          <button type="button" class="text-xs font-medium underline-offset-4 hover:underline" @click="choose(step === 'totp' ? 'recovery' : 'totp')">
            {{ step === 'totp' ? t('auth.factor.recovery.link') : t('auth.factor.totp') }}
          </button>
          <button type="button" class="text-xs text-muted-foreground underline-offset-4 hover:text-foreground hover:underline" @click="choose('password')">
            {{ t('auth.back') }}
          </button>
        </div>
      </div>
    </form>
  </Frame>
  <Frame v-else :title="step === 'sso' ? t('auth.sso.title') : t('auth.signin.title')" :detail="step === 'sso' ? t('auth.sso.detail') : t('auth.signin.detail')" notice>
    <Social v-if="step === 'email'" @sso="choose('sso')" @passkey="authenticate" />
    <form class="flex flex-col gap-6" @submit.prevent="submit">
      <Field class="gap-2">
        <div class="flex items-center justify-between">
          <FieldLabel for="email" class="text-xs">
            {{ t('auth.email') }}
          </FieldLabel>
          <button v-if="step === 'password'" type="button" class="text-xs text-muted-foreground underline-offset-4 hover:text-foreground hover:underline" @click="choose('email')">
            {{ t('auth.other') }}
          </button>
        </div>
        <Email id="email" v-model="email" :readonly="step === 'password'" />
      </Field>
      <Field v-if="step === 'password'" class="gap-2">
        <div class="flex items-center justify-between">
          <FieldLabel for="password" class="text-xs">
            {{ t('auth.password') }}
          </FieldLabel>
          <NuxtLink :to="{ path: '/reset', query: route.query }" class="text-xs text-muted-foreground underline-offset-4 hover:text-foreground hover:underline">
            {{ t('auth.signin.forgot') }}
          </NuxtLink>
        </div>
        <Password id="password" v-model="password" autocomplete="current-password" autofocus />
        <FieldDescription v-if="fallback" class="text-xs">
          {{ t('auth.sso.fallback') }}
        </FieldDescription>
      </Field>
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <div class="flex flex-col gap-3">
        <Action :pending="pending">
          {{ step === 'password' ? t('auth.signin.title') : t('auth.next') }}
        </Action>
        <p class="text-center text-xs text-muted-foreground">
          <button v-if="step === 'sso'" type="button" class="font-medium text-foreground underline-offset-4 hover:underline" @click="choose('email')">
            {{ t('auth.sso.others') }}
          </button>
          <template v-else>
            {{ t('auth.signin.none') }}
            <NuxtLink :to="{ path: '/signup', query: route.query }" class="font-medium text-foreground underline-offset-4 hover:underline">
              {{ t('auth.signin.create') }}
            </NuxtLink>
          </template>
        </p>
      </div>
    </form>
  </Frame>
</template>
