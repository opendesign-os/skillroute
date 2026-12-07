<script setup lang="ts">
import type { Symptom } from '@skillroute/models'
import type { Listing } from '@skillroute/models/ingest'
import {
  Boxes,
  Building2,
  ChevronRight,
  CircleCheck,
  CircleX,
  ClipboardCheck,
  Copy,
  Eye,
  GitBranch,
  GitCommitHorizontal,
  Globe,
  HeartPulse,
  Lock,
  Megaphone,
  ShieldAlert,
  Swords,
} from '@lucide/vue'
import { Metric, Page, Panel, Tag } from '@skillroute/components'
import { useAgo } from '@skillroute/composables'
import { useListReviews } from '@skillroute/queries/ingest'
import { Button } from '@skillroute/shadcn/components/button'
import { Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemTitle } from '@skillroute/shadcn/components/item'
import { Link, linkOptions } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Activity } from '../../components'
import { useCatalog, useFeed, useRecent, useViewer } from '../../composables'
import { short, verdicts, versionOf } from '../../utils'

const { t, n } = useI18n()
const ago = useAgo()
const { allowed } = useViewer()
const { skills, find, diagnoses } = useCatalog()
const recent = useRecent()
const week = useFeed(7)

const reviewer = computed(() => allowed('reviews'))
const maintainer = computed(() => allowed('health'))
const reviews = useListReviews({ query: { enabled: reviewer } })
const approvals = computed(() => (reviewer.value ? (reviews.data.value?.approvals ?? []) : []))
const waiting = computed(() => approvals.value.filter((item) => item.version))
const asking = computed(() => approvals.value.filter((item) => !item.version))
const issues = computed(() => (maintainer.value ? diagnoses.value : []))
const listings = computed(() => skills.data.value ?? [])
const latest = computed(() => recent.data.value?.events.slice(0, 6) ?? [])
const happened = (action: string) => (week.data.value ?? []).filter((event) => event.action === action).length

const visible = (visibility: Listing['visibility']) => n(listings.value.filter((skill) => skill.visibility === visibility).length, 'integer')
const diagnosed = (symptom: Symptom) => issues.value.filter((item) => item.symptom === symptom).length

const metrics = computed(() => [
  {
    link: linkOptions({ to: '/skills' }),
    label: t('overview.metrics.skills'),
    icon: Boxes,
    value: n(listings.value.length, 'integer'),
    rows: [
      { label: t('visibility.public'), value: visible('public'), icon: Globe },
      { label: t('visibility.internal'), value: visible('internal'), icon: Building2 },
      { label: t('visibility.private'), value: visible('private'), icon: Lock },
    ],
  },
  {
    link: undefined,
    label: t('overview.metrics.versions'),
    icon: GitCommitHorizontal,
    value: n(happened('ingest'), 'integer'),
    rows: [
      { label: t('action.approve'), value: n(happened('approve'), 'integer'), icon: CircleCheck },
      { label: t('action.reject'), value: n(happened('reject'), 'integer'), icon: CircleX },
      { label: t('action.channel'), value: n(happened('channel'), 'integer'), icon: GitBranch },
    ],
  },
  {
    link: reviewer.value ? linkOptions({ to: '/reviews' }) : undefined,
    label: t('overview.metrics.pending'),
    icon: ClipboardCheck,
    value: n(approvals.value.length, 'integer'),
    rows: [
      { label: t('reviews.tabs.versions'), value: n(waiting.value.length, 'integer'), icon: ClipboardCheck },
      { label: t('reviews.tabs.visibility'), value: n(asking.value.length, 'integer'), icon: Eye },
      { label: t('overview.failed'), value: n(waiting.value.filter((item) => item.scan === 'fail').length, 'integer'), icon: ShieldAlert },
    ],
  },
  {
    link: maintainer.value ? linkOptions({ to: '/health' }) : undefined,
    label: t('overview.metrics.issues'),
    icon: HeartPulse,
    value: n(issues.value.length, 'integer'),
    rows: [
      { label: t('health.tabs.silent'), value: n(diagnosed('silent'), 'integer'), icon: Megaphone },
      { label: t('health.tabs.rivals'), value: n(diagnosed('rivals'), 'integer'), icon: Swords },
      { label: t('health.tabs.duplicates'), value: n(diagnosed('duplicates'), 'integer'), icon: Copy },
    ],
  },
])

const queue = computed(() =>
  [
    ...waiting.value.map((item) => ({
      key: `${item.uri}@${item.version}`,
      uri: item.uri,
      title: versionOf({ id: item.version!, label: item.label }),
      tag: item.scan ? { tone: verdicts[item.scan], text: `${t('term.scan')} ${t(`verdict.${item.scan}`)}` } : { tone: 'orange' as const, text: t('state.review') },
      meta: `${item.created_by} · ${ago(item.created_at)}`,
      link: linkOptions({ to: '/skills/$skill/versions/$version', params: { skill: short(item.uri), version: item.version! } }),
    })),
    ...asking.value.map((item) => ({
      key: `${item.uri}:${item.visibility}`,
      uri: item.uri,
      title: t('reviews.change', { from: find(item.uri)?.visibility ?? '', to: item.visibility }),
      tag: { tone: 'blue' as const, text: t('kind.visibility') },
      meta: `${item.created_by} · ${ago(item.created_at)}`,
      link: linkOptions({ to: '/reviews', search: { tab: 'visibility' } }),
    })),
  ].slice(0, 5),
)

const symptoms = computed(() => (['silent', 'rivals', 'duplicates', 'short'] as const).map((symptom) => ({ symptom, count: diagnosed(symptom) })))
</script>

<template>
  <Page :title="t('overview.title')" :description="t('overview.description')">
    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <template v-for="metric in metrics" :key="metric.label">
        <Link v-if="metric.link" v-bind="metric.link" class="rounded-xl outline-none focus-visible:ring-3 focus-visible:ring-ring/50 [&>*]:transition-colors hover:[&>*]:border-foreground/20">
          <Metric :label="metric.label" :icon="metric.icon" :value="metric.value" :rows="metric.rows" />
        </Link>
        <Metric v-else :label="metric.label" :icon="metric.icon" :value="metric.value" :rows="metric.rows" />
      </template>
    </div>

    <div class="grid items-start gap-4 xl:grid-cols-[1.4fr_1fr]">
      <Panel :title="t('overview.pending')">
        <template v-if="reviewer" #actions>
          <Button variant="ghost" size="xs" class="text-muted-foreground" as-child>
            <Link to="/reviews">
              {{ t('ui.view') }}
              <ChevronRight />
            </Link>
          </Button>
        </template>
        <ItemGroup v-if="queue.length" class="-mx-2 gap-0.5">
          <Item v-for="item in queue" :key="item.key" size="sm" class="px-2 py-2.5" as-child>
            <Link v-bind="item.link">
              <ItemContent class="min-w-0 gap-0.5">
                <ItemTitle class="w-full truncate">
                  {{ short(item.uri) }}
                </ItemTitle>
                <ItemDescription class="truncate text-xs">
                  {{ item.meta }}
                </ItemDescription>
              </ItemContent>
              <ItemActions>
                <span class="font-mono text-xs text-foreground/80">{{ item.title }}</span>
                <Tag :tone="item.tag.tone" dot>
                  {{ item.tag.text }}
                </Tag>
              </ItemActions>
            </Link>
          </Item>
        </ItemGroup>
        <p v-else class="py-6 text-center text-muted-foreground">
          {{ t('overview.idle') }}
        </p>
      </Panel>
      <Panel :title="t('overview.recent')">
        <Activity :events="latest" class="-mx-2" />
      </Panel>
    </div>

    <Panel v-if="maintainer" :title="t('overview.health')">
      <template #actions>
        <Button variant="ghost" size="xs" class="text-muted-foreground" as-child>
          <Link to="/health">
            {{ t('ui.view') }}
            <ChevronRight />
          </Link>
        </Button>
      </template>
      <div class="grid gap-3 sm:grid-cols-2 xl:grid-cols-4">
        <Item v-for="item in symptoms" :key="item.symptom" variant="outline" size="sm" class="items-start" as-child>
          <Link to="/health" :search="{ tab: item.symptom }">
            <ItemContent class="gap-1.5">
              <ItemTitle class="w-full justify-between">
                {{ t(`health.tabs.${item.symptom}`) }}
                <span class="text-lg font-semibold tabular-nums" :class="item.count ? 'text-bad' : 'text-muted-foreground'">{{ n(item.count, 'integer') }}</span>
              </ItemTitle>
              <ItemDescription class="text-xs">
                {{ t(`health.suggestions.${item.symptom}`) }}
              </ItemDescription>
            </ItemContent>
          </Link>
        </Item>
      </div>
    </Panel>
  </Page>
</template>
