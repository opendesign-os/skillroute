<script setup lang="ts">
import type { Symptom } from '@skillroute/models'
import type { Listing } from '@skillroute/models/ingest'
import { ChevronRight } from '@lucide/vue'
import { Board, Enum, Page, Panel, Strip } from '@skillroute/components'
import { useTime } from '@skillroute/composables'
import { useListReviews } from '@skillroute/queries/ingest'
import { Button } from '@skillroute/shadcn/components/button'
import { Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemTitle } from '@skillroute/shadcn/components/item'
import { Link, linkOptions } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { Activity } from '../../components'
import { useCatalog, useFeed, useRecent, useViewer } from '../../composables'
import { short, versionOf } from '../../utils'

const { t, n } = useI18n()
const time = useTime()
const { allowed } = useViewer()
const { skills, find, diagnoses } = useCatalog()
const recent = useRecent()
const week = useFeed(7)

const reviewer = computed(() => allowed('/reviews'))
const maintainer = computed(() => allowed('/health'))
const reviews = useListReviews({ query: { enabled: reviewer } })
const approvals = computed(() => (reviewer.value ? (reviews.data.value?.approvals ?? []) : []))
const waiting = computed(() => approvals.value.filter((item) => item.version))
const asking = computed(() => approvals.value.filter((item) => !item.version))
const issues = computed(() => (maintainer.value ? diagnoses.value : []))
const listings = computed(() => skills.data.value ?? [])
const latest = computed(() => recent.data.value?.events.slice(0, 6) ?? [])
const happened = (action: string) => (week.data.value ?? []).filter((event) => event.action === action).length

const visible = (visibility: Listing['visibility']) => listings.value.filter((skill) => skill.visibility === visibility).length
const diagnosed = (symptom: Symptom) => issues.value.filter((item) => item.symptom === symptom).length
const parts = (items: Array<[string, number]>) => items.map(([label, value]) => ({ label, value, detail: n(value, 'integer') }))

const metrics = computed(() => [
  {
    label: t('overview.metrics.skills'),
    value: n(listings.value.length, 'integer'),
    parts: parts([
      [t('visibility.public'), visible('public')],
      [t('visibility.internal'), visible('internal')],
      [t('visibility.private'), visible('private')],
    ]),
  },
  {
    label: t('overview.metrics.versions'),
    value: n(happened('ingest'), 'integer'),
    parts: parts([
      [t('action.approve'), happened('approve')],
      [t('action.reject'), happened('reject')],
      [t('action.channel'), happened('channel')],
    ]),
  },
  {
    label: t('overview.metrics.pending'),
    value: n(approvals.value.length, 'integer'),
    parts: parts([
      [t('reviews.tabs.versions'), waiting.value.length],
      [t('reviews.tabs.visibility'), asking.value.length],
      [t('overview.failed'), waiting.value.filter((item) => item.scan === 'fail').length],
    ]),
  },
  {
    label: t('overview.metrics.issues'),
    value: n(issues.value.length, 'integer'),
    parts: parts([
      [t('health.tabs.silent'), diagnosed('silent')],
      [t('health.tabs.rivals'), diagnosed('rivals')],
      [t('health.tabs.duplicates'), diagnosed('duplicates')],
    ]),
  },
])

const label = (visibility?: Listing['visibility']) => (visibility ? t(`visibility.${visibility}`) : '')

const queue = computed(() =>
  [
    ...waiting.value.map((item) => ({
      key: `${item.uri}@${item.version}`,
      uri: item.uri,
      title: versionOf({ id: item.version!, label: item.label }),
      version: item.version,
      scan: item.scan,
      meta: `${item.created_by} · ${time(item.created_at)}`,
      link: linkOptions({ to: '/skills/$skill/versions/$version', params: { skill: short(item.uri), version: item.version! } }),
    })),
    ...asking.value.map((item) => ({
      key: `${item.uri}:${item.visibility}`,
      uri: item.uri,
      title: t('reviews.change', { from: label(find(item.uri)?.visibility), to: label(item.visibility) }),
      version: undefined,
      scan: undefined,
      meta: `${item.created_by} · ${time(item.created_at)}`,
      link: linkOptions({ to: '/reviews', search: { tab: 'visibility' } }),
    })),
  ].slice(0, 5),
)

const symptoms = computed(() => (['silent', 'rivals', 'duplicates', 'short'] as const).map((symptom) => ({ symptom, count: diagnosed(symptom) })))
</script>

<template>
  <Page :title="t('overview.title')" :description="t('overview.description')">
    <Strip :items="metrics" />

    <Board class="items-stretch lg:grid-cols-3">
      <Panel class="lg:col-span-2" :title="t('overview.pending')" :message="queue.length ? undefined : t('overview.idle')">
        <template v-if="reviewer" #actions>
          <Button variant="ghost" size="xs" class="text-muted-foreground" as-child>
            <Link to="/reviews">
              {{ t('ui.view') }}
              <ChevronRight />
            </Link>
          </Button>
        </template>
        <ItemGroup class="-mx-2 gap-0.5">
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
                <span v-if="item.scan" class="text-xs text-muted-foreground">{{ t('term.scan') }}</span>
                <Enum v-if="item.scan" kind="verdict" :value="item.scan" dot />
                <Enum v-else-if="item.version" kind="state" value="review" dot />
                <Enum v-else kind="kind" value="visibility" dot />
              </ItemActions>
            </Link>
          </Item>
        </ItemGroup>
      </Panel>
      <Panel :title="t('overview.recent')" :message="latest.length ? undefined : t('ui.quiet')">
        <Activity :events="latest" class="-mx-2" />
      </Panel>
    </Board>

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
        <Item v-for="item in symptoms" :key="item.symptom" size="sm" class="items-start rounded-lg bg-muted/60 hover:bg-muted" as-child>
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
