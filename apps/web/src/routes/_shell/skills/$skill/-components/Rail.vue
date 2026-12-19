<script setup lang="ts">
import { ArrowRight } from '@lucide/vue'
import { Delta, Enum, Panel, ratio, Spark, useChange } from '@skillroute/components'
import { useTime } from '@skillroute/composables'
import { ingest, router } from '@skillroute/queries'
import { Button, Skeleton } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Snippet } from '../../../../../components'
import { useMe } from '../../../../../composables'
import { absolute, basename, entry, period } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t, n } = useI18n()
const time = useTime()
const { held } = useMe()
const change = useChange()
const { path, key, detail, newest } = useSkill(() => props.skill)

const latest = ingest.useGetVersion(key, () => newest.value ?? '', { query: { enabled: () => Boolean(newest.value) } })
const scan = computed(() => latest.data.value?.reviews.find((review) => review.kind === 'scan'))

const snippets = computed(() => [
  { key: 'uri', value: absolute(path.value) },
  ...(detail.value?.listed ? [{ key: 'command', value: `/${basename(path.value)}` }] : []),
  { key: 'load', value: JSON.stringify({ name: 'load', arguments: { uri: entry(path.value) } }) },
])

const measured = computed(() => held('skills.stats.read'))
const recent = router.useGetUsage(() => ({ ...period('30d'), skill_uri: absolute(path.value), by: 'harness' as const }), { query: { enabled: measured, staleTime: 5 * 60_000 } })
const summary = computed(() => recent.data.value)
const figures = computed(() => {
  const total = summary.value?.total
  if (!total) return []
  return [
    { key: 'recommended', value: n(total.recommended, 'integer') },
    { key: 'members', value: n(total.members, 'integer') },
    { key: 'adoption', value: total.recommended ? n(ratio(total.adopted, total.recommended), 'percent') : '—' },
  ]
})
</script>

<template>
  <div class="flex min-w-0 flex-col gap-4">
    <Panel :title="t('skill.snippets.title')" :description="t('skill.snippets.description')">
      <Snippet v-for="snippet in snippets" :key="snippet.key" :label="t(`skill.snippets.${snippet.key}`)" :value="snippet.value" />
    </Panel>
    <Panel v-if="measured" :title="t('skill.recent.title')">
      <template #actions>
        <Button variant="ghost" size="sm" class="-mr-2 h-7 px-2 text-xs text-muted-foreground" as-child>
          <Link to="/skills/$skill" :params="{ skill: path }" :search="{ tab: 'usage' }">
            {{ t('skill.recent.open') }}
            <ArrowRight />
          </Link>
        </Button>
      </template>
      <p v-if="recent.isError.value && !summary" class="flex items-center gap-2 text-muted-foreground">
        {{ t('ui.unavailable') }}
        <Button variant="link" size="sm" class="h-auto p-0" @click="recent.refetch()">{{ t('ui.retry') }}</Button>
      </p>
      <Skeleton v-else-if="!summary" class="h-28 w-full" />
      <template v-else>
        <div class="flex items-end gap-3">
          <div class="min-w-0 flex-1">
            <p class="text-xs text-muted-foreground">
              {{ t('usage.measures.loaded') }}
            </p>
            <p class="mt-0.5 flex items-center gap-2">
              <span class="text-2xl leading-8 font-semibold tracking-tight tabular-nums">{{ n(summary.total.loaded, 'integer') }}</span>
              <Delta :change="change(summary.total.loaded, summary.previous.loaded)" :title="t('ui.compare')" />
            </p>
          </div>
          <Spark :values="summary.series.map((point) => point.loaded)" mark="area" :height="36" class="w-24 shrink-0" />
        </div>
        <dl class="grid grid-cols-3 gap-2 border-t pt-3">
          <div v-for="figure in figures" :key="figure.key" class="min-w-0">
            <dt class="truncate text-xs text-muted-foreground">
              {{ t(`usage.measures.${figure.key}`) }}
            </dt>
            <dd class="mt-0.5 font-semibold tabular-nums">
              {{ figure.value }}
            </dd>
          </div>
        </dl>
      </template>
    </Panel>
    <Panel :title="t('skill.scan')">
      <div v-if="scan" class="flex items-center gap-2">
        <Enum kind="verdict" :value="scan.verdict" dot />
        <span class="text-xs text-muted-foreground">{{ time(scan.created_at) }}</span>
      </div>
      <p v-else class="text-muted-foreground">
        {{ t('skill.unscanned') }}
      </p>
    </Panel>
  </div>
</template>
