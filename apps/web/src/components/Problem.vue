<script setup lang="ts">
import type { ApiError } from '@skillroute/queries'
import { ShieldOff, TriangleAlert } from '@lucide/vue'
import { Notice } from '@skillroute/components'
import { reason } from '@skillroute/queries'
import { Button } from '@skillroute/shadcn'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import Apply from './Apply.vue'

const props = defineProps<{ error: unknown }>()

const emit = defineEmits<{ retry: [] }>()

const { t } = useI18n()
const applying = ref(false)

const forbidden = computed(() => (props.error as ApiError | null)?.status === 403)
</script>

<template>
  <Notice
    :icon="forbidden ? ShieldOff : TriangleAlert"
    :title="forbidden ? t('ui.forbidden') : t('ui.unavailable')"
    :description="reason(error) || t('ui.failed')"
    class="border-0 bg-transparent p-4 shadow-none md:p-4"
  >
    <Button v-if="forbidden" variant="outline" size="sm" @click="applying = true">
      {{ t('apply.title') }}
    </Button>
    <Button v-else variant="outline" size="sm" @click="emit('retry')">
      {{ t('ui.retry') }}
    </Button>
    <Apply v-if="forbidden" v-model:open="applying" />
  </Notice>
</template>
