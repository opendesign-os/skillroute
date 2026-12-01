<script setup lang="ts">
import { CommandDialog } from '@skillroute/shadcn/components/command'
import { useEventListener } from '@vueuse/core'
import { useI18n } from 'vue-i18n'
import Commands from './Commands.vue'

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()

useEventListener(document, 'keydown', (event) => {
  if (event.key.toLowerCase() !== 'k' || !(event.metaKey || event.ctrlKey)) return
  event.preventDefault()
  open.value = !open.value
})
</script>

<template>
  <CommandDialog v-model:open="open" :title="t('shell.command')" :description="t('shell.palette')">
    <Commands @done="open = false" />
  </CommandDialog>
</template>
