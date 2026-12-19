<script setup lang="ts">
import { Badge, Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemMedia, ItemTitle, Progress } from '@skillroute/shadcn'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'

const props = defineProps<{ steps: Array<{ key: string; label: string; value: number; tone: string }> }>()

const { t, n } = useI18n()

const top = computed(() => Math.max(1, ...props.steps.map((step) => step.value)))
const rows = computed(() =>
  props.steps.map((step, index) => {
    const before = index ? (props.steps[index - 1]?.value ?? 0) : undefined
    return { ...step, share: (step.value / top.value) * 100, rate: before === undefined ? undefined : before ? step.value / before : 0 }
  }),
)
const overall = computed(() => {
  const first = props.steps[0]?.value ?? 0
  return first ? (props.steps.at(-1)?.value ?? 0) / first : 0
})
</script>

<template>
  <div class="flex flex-1 flex-col gap-4">
    <ItemGroup class="gap-3.5">
      <Item v-for="(row, index) in rows" :key="row.key" size="sm" class="gap-x-2 gap-y-1.5 p-0">
        <ItemMedia>
          <Badge variant="count" class="size-5 justify-center rounded-full p-0">{{ index + 1 }}</Badge>
        </ItemMedia>
        <ItemContent class="min-w-0">
          <ItemTitle class="text-[13px] font-normal">{{ row.label }}</ItemTitle>
        </ItemContent>
        <ItemActions class="text-[13px] font-semibold tabular-nums">{{ n(row.value, 'integer') }}</ItemActions>
        <Progress :model-value="row.share" class="h-2.5 basis-full" :class="row.tone" :aria-label="row.label" />
        <ItemDescription v-if="row.rate !== undefined" class="basis-full text-xs tabular-nums">{{ t('usage.funnel.rate', { rate: n(row.rate, 'precise') }) }}</ItemDescription>
      </Item>
    </ItemGroup>
    <Item variant="muted" size="sm" class="mt-auto px-3 py-2">
      <ItemContent>
        <ItemDescription class="text-[13px]">{{ t('usage.funnel.overall') }}</ItemDescription>
      </ItemContent>
      <ItemActions class="text-[13px] font-semibold tabular-nums">{{ n(overall, 'precise') }}</ItemActions>
    </Item>
  </div>
</template>
