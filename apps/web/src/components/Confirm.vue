<script setup lang="ts">
import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
  AlertDialogTrigger,
} from '@skillroute/shadcn/components/alert-dialog'
import { Button } from '@skillroute/shadcn/components/button'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { useI18n } from 'vue-i18n'

withDefaults(defineProps<{ title: string; description: string; action: string; busy?: boolean }>(), { busy: false })

const emit = defineEmits<{ confirm: [] }>()

const open = defineModel<boolean>('open', { default: false })

const { t } = useI18n()
</script>

<template>
  <AlertDialog :open="open" @update:open="(value) => (value || !busy) && (open = value)">
    <AlertDialogTrigger v-if="$slots.default" as-child>
      <slot />
    </AlertDialogTrigger>
    <AlertDialogContent>
      <AlertDialogHeader>
        <AlertDialogTitle>{{ title }}</AlertDialogTitle>
        <AlertDialogDescription>{{ description }}</AlertDialogDescription>
      </AlertDialogHeader>
      <AlertDialogFooter>
        <AlertDialogCancel :disabled="busy">
          {{ t('ui.cancel') }}
        </AlertDialogCancel>
        <Button variant="destructive" :disabled="busy" @click="emit('confirm')">
          <Spinner v-if="busy" />
          {{ action }}
        </Button>
      </AlertDialogFooter>
    </AlertDialogContent>
  </AlertDialog>
</template>
