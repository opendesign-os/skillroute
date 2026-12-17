<script setup lang="ts">
import { Eye, EyeOff, Info, Lock } from '@lucide/vue'
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@skillroute/shadcn'

defineOptions({ inheritAttrs: false })

defineProps<{ rules?: boolean }>()

const model = defineModel<string>({ required: true })

const { t } = useI18n()
const visible = ref(false)
</script>

<template>
  <InputGroup class="h-9">
    <InputGroupInput v-model="model" v-bind="$attrs" :type="visible ? 'text' : 'password'" :minlength="rules ? 12 : undefined" required maxlength="128" />
    <InputGroupAddon>
      <Lock />
    </InputGroupAddon>
    <InputGroupAddon align="inline-end">
      <InputGroupButton size="icon-xs" :aria-label="visible ? t('auth.hide') : t('auth.show')" @click="visible = !visible">
        <EyeOff v-if="visible" />
        <Eye v-else />
      </InputGroupButton>
    </InputGroupAddon>
  </InputGroup>
  <p v-if="rules" class="flex items-center gap-1.5 text-xs text-muted-foreground">
    <Info class="size-3.5 shrink-0" />
    {{ t('auth.rules.password') }}
  </p>
</template>
