<script setup lang="ts">
import { PinInput, PinInputGroup, PinInputSlot } from '@skillroute/shadcn'

const model = defineModel<string>({ required: true })
const emit = defineEmits<{ complete: [] }>()

const { t } = useI18n()
const digits = computed({
  get: () => [...model.value].map(Number),
  set: (value: number[]) => {
    model.value = value.join('')
  },
})
</script>

<template>
  <PinInput v-model="digits" type="number" otp @complete="emit('complete')">
    <PinInputGroup class="w-full gap-2">
      <PinInputSlot
        v-for="index in 6"
        :key="index"
        :index="index - 1"
        :aria-label="t('auth.digit', { n: index })"
        class="h-12 w-auto min-w-0 flex-1 rounded-lg border text-lg font-medium first:rounded-lg last:rounded-lg"
      />
    </PinInputGroup>
  </PinInput>
</template>
