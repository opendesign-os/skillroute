<script setup lang="ts">
import { Badge, Button, Field, FieldError, FieldLabel } from '@skillroute/shadcn'
import { useClipboard } from '@vueuse/core'
import { renderSVG } from 'uqr'

defineProps<{ enabled?: boolean | null, credential?: boolean }>()

const { t } = useI18n()
const { pending, failure, run } = useRequest()
const { copy, copied } = useClipboard()
const step = ref<'idle' | 'password' | 'scan' | 'codes'>('idle')
const intent = ref<'enable' | 'regenerate' | 'disable'>('enable')
const password = ref('')
const code = ref('')
const uri = ref('')
const codes = ref<string[]>([])
const image = computed(() => `data:image/svg+xml;utf8,${encodeURIComponent(renderSVG(uri.value, { border: 2 }))}`)
const secret = computed(() => new URL(uri.value).searchParams.get('secret'))

function choose(next: typeof step.value) {
  failure.value = ''
  password.value = ''
  code.value = ''
  step.value = next
}

function start(next: typeof intent.value) {
  intent.value = next
  choose('password')
}

async function confirm() {
  if (intent.value === 'enable') {
    const { data } = await run(() => auth.twoFactor.enable({ password: password.value }))
    if (data?.method !== 'totp') return
    uri.value = data.totpURI
    codes.value = data.backupCodes
    return choose('scan')
  }
  if (intent.value === 'regenerate') {
    const { data } = await run(() => auth.twoFactor.generateBackupCodes({ password: password.value }))
    if (!data) return
    codes.value = data.backupCodes
    return choose('codes')
  }
  const { error } = await run(() => auth.twoFactor.disable({ password: password.value }))
  if (!error) choose('idle')
}

async function verify() {
  const { error } = await run(() => auth.twoFactor.verifyTotp({ code: code.value }))
  if (error) code.value = ''
  else choose('codes')
}
</script>

<template>
  <AccountSection :title="t('auth.account.factor.title')" :detail="credential === false ? t('auth.account.factor.none') : t('auth.account.factor.detail')">
    <template #action>
      <Badge :variant="enabled ? 'green' : 'gray'" dot>
        {{ enabled ? t('auth.account.factor.on') : t('auth.account.factor.off') }}
      </Badge>
    </template>
    <div v-if="step === 'idle' && credential" class="flex gap-2">
      <template v-if="enabled">
        <Button type="button" variant="outline" size="sm" @click="start('regenerate')">
          {{ t('auth.account.factor.regenerate') }}
        </Button>
        <Button type="button" variant="ghost" size="sm" @click="start('disable')">
          {{ t('auth.account.factor.disable') }}
        </Button>
      </template>
      <Button v-else type="button" size="sm" @click="start('enable')">
        {{ t('auth.account.factor.enable') }}
      </Button>
    </div>
    <form v-else-if="step === 'password'" class="flex flex-col gap-4 sm:max-w-sm" @submit.prevent="confirm">
      <Field class="gap-2">
        <FieldLabel for="confirmation" class="text-xs">
          {{ t('auth.account.factor.password') }}
        </FieldLabel>
        <Password id="confirmation" v-model="password" autocomplete="current-password" autofocus />
      </Field>
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <div class="flex gap-2">
        <Button type="submit" size="sm" :disabled="pending">
          {{ t('auth.account.factor.confirm') }}
        </Button>
        <Button type="button" variant="ghost" size="sm" @click="choose('idle')">
          {{ t('ui.cancel') }}
        </Button>
      </div>
    </form>
    <form v-else-if="step === 'scan'" class="flex flex-col gap-4" @submit.prevent="verify">
      <p class="text-xs text-muted-foreground">
        {{ t('auth.account.factor.scan') }}
      </p>
      <div class="flex flex-col gap-4 sm:flex-row sm:items-center">
        <img :src="image" alt="" class="size-40 rounded-md bg-white">
        <div class="flex min-w-0 flex-col gap-1">
          <span class="text-xs text-muted-foreground">{{ t('auth.account.factor.secret') }}</span>
          <code class="break-all font-mono text-sm">{{ secret }}</code>
        </div>
      </div>
      <div class="sm:max-w-sm">
        <Code v-model="code" @complete="verify" />
      </div>
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <div class="flex gap-2">
        <Button type="submit" size="sm" :disabled="pending || code.length < 6">
          {{ t('auth.account.factor.verify') }}
        </Button>
        <Button type="button" variant="ghost" size="sm" @click="choose('idle')">
          {{ t('ui.cancel') }}
        </Button>
      </div>
    </form>
    <div v-else-if="step === 'codes'" class="flex flex-col gap-4">
      <p class="text-xs text-muted-foreground">
        {{ t('auth.account.factor.codes') }}
      </p>
      <ul class="grid grid-cols-2 gap-x-6 gap-y-1 rounded-md border bg-muted/30 p-3 font-mono text-sm sm:grid-cols-5">
        <li v-for="item in codes" :key="item">
          {{ item }}
        </li>
      </ul>
      <div class="flex gap-2">
        <Button type="button" size="sm" @click="choose('idle')">
          {{ t('auth.account.factor.saved') }}
        </Button>
        <Button type="button" variant="outline" size="sm" @click="copy(codes.join('\n'))">
          {{ copied ? t('ui.copied') : t('ui.copy') }}
        </Button>
      </div>
    </div>
  </AccountSection>
</template>
