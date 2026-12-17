<script setup lang="ts">
import { useCountdown } from '@vueuse/core'

const props = defineProps<{ email: string, type: 'email-verification' | 'forget-password' }>()
const emit = defineEmits<{ failure: [message: string] }>()

const { t } = useI18n()
const reason = useReason()
const cooldown = useCountdown(60)

onMounted(() => cooldown.start())

async function resend() {
  const { error } = await auth.emailOtp.sendVerificationOtp({ email: props.email, type: props.type })
  if (error) emit('failure', reason(error))
  else cooldown.start()
}
</script>

<template>
  <p class="text-center text-xs text-muted-foreground">
    {{ t('auth.verify.missing') }}
    <span v-if="cooldown.remaining.value > 0" class="tabular-nums">{{ t('auth.verify.wait', { time: clock(cooldown.remaining.value) }) }}</span>
    <button v-else type="button" class="font-medium text-foreground underline-offset-4 hover:underline" @click="resend">
      {{ t('auth.verify.resend') }}
    </button>
  </p>
</template>
