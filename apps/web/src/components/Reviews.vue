<script setup lang="ts">
import { Badge } from '@skillroute/shadcn/components/badge'
import type { Finding, Review } from '@skillroute/models/ingest'
import { useAgo } from '@skillroute/composables'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { severities, verdicts } from '../utils'
import Uri from './Uri.vue'

const props = defineProps<{ reviews: Review[] }>()

const { t, n } = useI18n()
const ago = useAgo()

const weight: Record<Review['verdict'], number> = { fail: 0, rejected: 1, warn: 2, pass: 3, approved: 4 }

const sorted = computed(() => [...props.reviews].sort((a, b) => weight[a.verdict] - weight[b.verdict]))

const duplicates = (review: Review) => (review.kind === 'duplicates' ? (review.detail as { duplicates: Array<{ uri: string; similarity: number }> }).duplicates : [])
const findings = (review: Review) =>
  review.kind === 'scan' ? [...(review.detail as { findings: Finding[] }).findings].sort((a, b) => Number(a.severity !== 'error') - Number(b.severity !== 'error')) : []
const comment = (review: Review) => (review.detail as { comment?: string } | null)?.comment ?? ''
</script>

<template>
  <ul class="divide-y">
    <li v-for="review in sorted" :key="`${review.kind}-${review.at}`" class="space-y-2 py-3 first:pt-0 last:pb-0">
      <div class="flex items-center gap-2">
        <span class="font-medium">{{ t(`kind.${review.kind}`) }}</span>
        <Badge :variant="verdicts[review.verdict]" dot>
          {{ t(`verdict.${review.verdict}`) }}
        </Badge>
        <span class="ml-auto truncate text-xs text-muted-foreground">{{ review.actor }} · {{ ago(review.at) }}</span>
      </div>
      <ul v-if="duplicates(review).length" class="space-y-1 text-[13px]">
        <li v-for="item in duplicates(review)" :key="item.uri" class="flex items-center justify-between gap-3">
          <Uri :uri="item.uri" />
          <span class="text-muted-foreground tabular-nums">{{ t('version.similarity', { value: n(item.similarity, 'decimal') }) }}</span>
        </li>
      </ul>
      <ul v-if="findings(review).length" class="space-y-1 text-[13px]">
        <li v-for="item in findings(review)" :key="`${item.field}-${item.message}`" class="flex items-start gap-2">
          <Badge :variant="severities[item.severity]">
            {{ t(`severity.${item.severity}`) }}
          </Badge>
          <span class="font-mono text-xs leading-5 text-muted-foreground">{{ item.field }}</span>
          <span class="min-w-0">{{ item.message }}</span>
        </li>
      </ul>
      <p v-if="comment(review)" class="text-[13px] text-foreground/80">
        {{ comment(review) }}
      </p>
    </li>
  </ul>
</template>
