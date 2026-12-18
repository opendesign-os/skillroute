<script setup lang="ts">
import { Copy } from '@lucide/vue'
import { useCopy } from '@skillroute/composables'
import { Field, FieldLabel, InputGroup, InputGroupAddon, InputGroupButton, InputGroupTextarea } from '@skillroute/shadcn'
import { useId } from 'vue'
import { useI18n } from 'vue-i18n'

defineProps<{ label: string; value: string }>()

const { t } = useI18n()
const copy = useCopy()
const id = useId()
</script>

<template>
  <Field class="gap-1.5">
    <FieldLabel :for="id" class="text-xs font-normal text-muted-foreground">
      {{ label }}
    </FieldLabel>
    <InputGroup class="bg-muted/40">
      <InputGroupTextarea :id="id" :model-value="value" readonly class="min-h-0 py-2 font-mono text-xs break-all" />
      <InputGroupAddon align="inline-end">
        <InputGroupButton type="button" size="icon-xs" :aria-label="t('ui.copy')" :title="t('ui.copy')" @click="copy(value)">
          <Copy />
        </InputGroupButton>
      </InputGroupAddon>
    </InputGroup>
  </Field>
</template>
