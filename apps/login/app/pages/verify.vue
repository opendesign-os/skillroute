<script setup lang="ts">
import { Mail } from '@lucide/vue'
import { FieldError } from '@skillroute/shadcn'

const { t } = useI18n()
const route = useRoute()
const { pending, failure, run } = useRequest()
const email = useState('email', () => '')
const code = ref('')

if (!email.value) await navigateTo({ path: '/signin', query: route.query })

async function submit() {
  const { data, error } = await run(() => auth.emailOtp.verifyEmail({ email: email.value, otp: code.value }))
  if (!error) return proceed(data)
  code.value = ''
}
</script>

<template>
  <Frame :icon="Mail" :title="t('auth.verify.title')" :detail="t('auth.verify.detail', { email })">
    <form class="flex flex-col gap-6" @submit.prevent="submit">
      <Code v-model="code" @complete="submit" />
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <div class="flex flex-col gap-3">
        <Action :pending="pending" :disabled="code.length < 6">
          {{ t('auth.verify.submit') }}
        </Action>
        <div class="flex flex-col items-center gap-2">
          <Resend :email="email" type="email-verification" @failure="failure = $event" />
          <NuxtLink :to="{ path: '/signup', query: route.query }" class="text-xs font-medium underline-offset-4 hover:underline">
            {{ t('auth.other') }}
          </NuxtLink>
        </div>
      </div>
    </form>
  </Frame>
</template>
