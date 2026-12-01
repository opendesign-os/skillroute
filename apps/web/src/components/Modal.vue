<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { Button } from '@skillroute/shadcn/components/button'
import { Dialog, DialogClose, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@skillroute/shadcn/components/dialog'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { useI18n } from 'vue-i18n'

const props = withDefaults(
  defineProps<{
    title: string
    description: string
    action?: string
    busy?: boolean
    disabled?: boolean
    destructive?: boolean
    class?: HTMLAttributes['class']
  }>(),
  { action: undefined, busy: false, disabled: false, destructive: false, class: undefined },
)

const emit = defineEmits<{ submit: [] }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()

function submit() {
  if (!props.busy && !props.disabled) emit('submit')
}
</script>

<template>
  <Dialog :open="open" @update:open="(value) => (value || !busy) && (open = value)">
    <DialogContent :class="props.class">
      <form class="grid min-w-0 gap-4" @submit.prevent="submit">
        <DialogHeader>
          <DialogTitle>{{ title }}</DialogTitle>
          <DialogDescription>{{ description }}</DialogDescription>
        </DialogHeader>
        <slot />
        <DialogFooter v-if="action">
          <slot name="footer" />
          <DialogClose as-child>
            <Button type="button" variant="outline" :disabled="busy">
              {{ t('ui.cancel') }}
            </Button>
          </DialogClose>
          <Button type="submit" :variant="destructive ? 'destructive' : 'default'" :disabled="busy || disabled">
            <Spinner v-if="busy" />
            {{ action }}
          </Button>
        </DialogFooter>
      </form>
    </DialogContent>
  </Dialog>
</template>
