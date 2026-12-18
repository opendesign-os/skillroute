<script setup lang="ts">
import type { HTMLAttributes } from 'vue'
import { Titlebar } from '@skillroute/components'
import { Button, Dialog, DialogClose, DialogContent, DialogFooter, Spinner } from '@skillroute/shadcn'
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
    <DialogContent :class="['gap-0 p-0', props.class]" :show-close-button="false">
      <form class="grid min-w-0" @submit.prevent="submit">
        <Titlebar :title="title" :description="description" />
        <div class="grid min-w-0 gap-4 p-5">
          <slot />
        </div>
        <DialogFooter v-if="action" class="border-t px-5 py-3">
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
