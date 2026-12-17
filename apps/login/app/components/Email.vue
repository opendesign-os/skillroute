<script setup lang="ts">
import { Mail } from '@lucide/vue'
import { InputGroup, InputGroupAddon, InputGroupInput } from '@skillroute/shadcn'

defineOptions({ inheritAttrs: false })

const model = defineModel<string>({ required: true })

const { t } = useI18n()
</script>

<template>
  <InputGroup class="h-9">
    <InputGroupInput v-model="model" v-bind="$attrs" type="email" autocomplete="username" :placeholder="t('auth.example')" required />
    <InputGroupAddon>
      <Mail />
    </InputGroupAddon>
  </InputGroup>
</template>
