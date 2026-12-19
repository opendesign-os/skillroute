<script setup lang="ts" generic="T extends string">
import { Download } from '@lucide/vue'
import { Menu } from '@skillroute/components'
import { Button } from '@skillroute/shadcn'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ formats: readonly T[]; busy?: boolean }>()
const emit = defineEmits<{ select: [format: T] }>()

const { t } = useI18n()
const items = computed(() => props.formats.map((format) => ({ label: t(`format.${format}`), select: () => emit('select', format) })))
</script>

<template>
  <Menu :items="items">
    <Button variant="outline" size="sm" :disabled="busy">
      <Download />
      {{ t('ui.export') }}
    </Button>
  </Menu>
</template>
