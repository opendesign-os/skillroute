<script setup lang="ts">
import { Button, Field, FieldDescription, FieldError, FieldLabel, Input } from '@skillroute/shadcn'

const props = defineProps<{ name: string, username?: string | null }>()

const { t } = useI18n()
const { pending, failure, run } = useRequest()
const name = ref(props.name)
const saved = ref(false)

async function save() {
  const { error } = await run(() => auth.updateUser({ name: name.value }))
  saved.value = !error
}
</script>

<template>
  <AccountSection :title="t('auth.account.profile.title')">
    <form class="flex flex-col gap-4" @submit.prevent="save">
      <div class="grid gap-4 sm:grid-cols-2">
        <Field class="gap-2">
          <FieldLabel for="name" class="text-xs">
            {{ t('auth.account.profile.name') }}
          </FieldLabel>
          <Input id="name" v-model="name" class="h-9" autocomplete="name" required maxlength="128" @input="saved = false" />
        </Field>
        <Field class="gap-2">
          <FieldLabel for="username" class="text-xs">
            {{ t('auth.account.profile.username') }}
          </FieldLabel>
          <Input id="username" :model-value="username ?? ''" class="h-9 font-mono" readonly />
          <FieldDescription class="text-xs">
            {{ t('auth.account.profile.fixed') }}
          </FieldDescription>
        </Field>
      </div>
      <FieldError v-if="failure">
        {{ failure }}
      </FieldError>
      <div class="flex items-center gap-3">
        <Button type="submit" size="sm" :disabled="pending || name === props.name">
          {{ t('auth.account.profile.save') }}
        </Button>
        <span v-if="saved" class="text-xs text-muted-foreground">{{ t('auth.account.profile.saved') }}</span>
      </div>
    </form>
  </AccountSection>
</template>
