<script setup lang="ts">
import { Search, X } from '@lucide/vue'
import { InputGroup, InputGroupAddon, InputGroupButton, InputGroupInput } from '@skillroute/shadcn'
import { ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'

defineProps<{ placeholder: string }>()

const model = defineModel<string>({ required: true })

const { t } = useI18n()
const text = ref(model.value)

watch(model, (value) => (text.value = value))

function submit() {
  const next = text.value.trim()
  if (next !== model.value) model.value = next
}

function clear() {
  text.value = ''
  model.value = ''
}
</script>

<template>
  <form class="min-w-[min(18rem,100%)] flex-1" @submit.prevent="submit">
    <InputGroup class="h-8">
      <InputGroupAddon>
        <Search />
      </InputGroupAddon>
      <InputGroupInput v-model="text" class="font-mono text-[13px]" :placeholder="placeholder" :aria-label="placeholder" @blur="submit" />
      <InputGroupAddon v-if="text" align="inline-end">
        <InputGroupButton size="icon-xs" :aria-label="t('ui.clear')" @click="clear">
          <X />
        </InputGroupButton>
      </InputGroupAddon>
    </InputGroup>
  </form>
</template>
