<script setup lang="ts">
import type { Series, Tile } from '@skillroute/components'
import type { ApiError } from '@skillroute/queries'
import { ClipboardCheck, FileClock, Globe, Hourglass, RefreshCw, ScanSearch } from '@lucide/vue'
import { Board, Chart, columnHelper, DataTable, Donut, Entity, Enum, Notice, Page, Panel, Segments, Strip, Titlebar, useDataTable } from '@skillroute/components'
import { day, useOptions, useTime } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import {
  Alert,
  AlertDescription,
  AlertTitle,
  Badge,
  Button,
  Checkbox,
  Field,
  FieldDescription,
  FieldError,
  FieldLabel,
  FieldLegend,
  FieldSet,
  Item,
  ItemActions,
  ItemContent,
  ItemGroup,
  ItemMedia,
  ItemSeparator,
  ItemTitle,
  Label,
  Sheet,
  SheetContent,
  SheetFooter,
  Skeleton,
  Spinner,
  Textarea,
} from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { useQueryClient } from '@tanstack/vue-query'
import { computed, h, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Files, Problem, Reviews, Skill } from '../../components'
import { useCatalog, useDirectory, useSearchParams } from '../../composables'
import { affected, daily, digest, label, param, personal, short, subject } from '../../utils'

type Approval = models.ingest.Approval
type Decision = models.ingest.ReviewVersionBody['decision']
type Scan = NonNullable<Approval['scan']>

const { search, update } = useSearchParams('/_shell/reviews')

const { t, n, d } = useI18n()
const time = useTime()
const client = useQueryClient()
const { find } = useCatalog()
const { name } = useDirectory()

const tabs = useOptions('reviews.tabs', models.ReviewTab.options)

const queue = ingest.useListReviews()
const approvals = computed(() => queue.data.value?.approvals ?? [])
const pending = computed(() => approvals.value.filter((item) => item.version))
const proposals = computed(() => approvals.value.filter((item) => !item.version))
const mine = (item: Approval) => item.created_by === subject() && !personal(item.uri)

const waited = computed(() => {
  const times = approvals.value.map((item) => new Date(item.created_at).getTime())
  return times.length ? Math.max(0, Math.floor((Date.now() - Math.min(...times)) / day)) : 0
})

const counts = computed<Record<models.ReviewTab, number>>(() => ({ versions: pending.value.length, visibility: proposals.value.length }))
const segments = computed(() => tabs.value.map((tab) => ({ ...tab, count: counts.value[tab.value] })))

const bands = [['day', 0, 1], ['week', 1, 7], ['older', 7, Infinity]] as const
const metrics = computed<Tile[]>(() => {
  const days = approvals.value.map((item) => (Date.now() - new Date(item.created_at).getTime()) / day)
  const own = proposals.value.filter(mine).length
  return [
    {
      label: t('reviews.metrics.versions'),
      icon: FileClock,
      value: n(pending.value.length, 'integer'),
      detail: t('reviews.metrics.versionsNote'),
      parts: models.ingest.Approval.shape.visibility.options.map((visibility) => ({ label: t(`visibility.${visibility}`), value: pending.value.filter((item) => item.visibility === visibility).length })),
    },
    {
      label: t('reviews.metrics.visibility'),
      icon: Globe,
      value: n(proposals.value.length, 'integer'),
      detail: t('reviews.metrics.visibilityNote'),
      parts: [{ label: t('reviews.metrics.open'), value: proposals.value.length - own }, { label: t('reviews.metrics.own'), value: own }],
    },
    {
      label: t('reviews.metrics.oldest'),
      icon: Hourglass,
      value: t('reviews.days', { n: waited.value }),
      detail: t('reviews.metrics.oldestNote'),
      mark: 'columns',
      parts: bands.map(([age, low, high]) => ({ label: t(`reviews.metrics.ages.${age}`), value: days.filter((value) => value >= low && value < high).length })),
    },
  ]
})

const span = 30
const waiting = computed(() => daily(approvals.value, (item) => item.created_at, span))
const labels = computed(() => waiting.value.dates.map((date) => d(date, 'day')))
const series = computed<Series[]>(() => [
  { key: 'versions', label: t('reviews.tabs.versions'), color: 'var(--chart-1)', mark: 'area', values: waiting.value.buckets.map((list) => list.filter((item) => item.version).length) },
  { key: 'visibility', label: t('reviews.tabs.visibility'), color: 'var(--chart-2)', mark: 'area', values: waiting.value.buckets.map((list) => list.filter((item) => !item.version).length) },
])
const recent = computed(() => waiting.value.buckets.some((list) => list.length))

const tones: Record<Scan, string> = { pass: 'var(--good)', warn: 'var(--chart-3)', fail: 'var(--bad)' }
const scans = computed(() => {
  const unscanned = pending.value.filter((item) => !item.scan).length
  return [
    ...(Object.keys(tones) as Scan[]).map((scan) => ({ label: t(`verdict.${scan}`), value: pending.value.filter((item) => item.scan === scan).length, color: tones[scan] })),
    ...(unscanned ? [{ label: t('reviews.unscanned'), value: unscanned, color: 'var(--chart-muted)' }] : []),
  ]
})

const selected = ref<Approval | null>(null)
const file = ref('')
const key = computed(() => (selected.value ? param(selected.value.uri) : ''))
const asking = computed(() => Boolean(selected.value && !selected.value.version))
const authored = computed(() => Boolean(selected.value && mine(selected.value)))
const version = ingest.useGetVersion(key, () => selected.value?.version ?? '', { query: { enabled: () => Boolean(selected.value?.version) } })
const skill = ingest.useGetSkill(key, { query: { enabled: asking } })
const versions = ingest.useListVersions(key, { query: { enabled: asking } })
const detail = computed(() => (selected.value?.version ? version.data.value : undefined))

const channels = computed(() => skill.data.value?.channels ?? [])
const published = computed(() =>
  (versions.data.value?.versions ?? [])
    .filter((item) => item.state === 'published')
    .map((item) => ({ ...item, channels: channels.value.filter((channel) => channel.version === item.id).map((channel) => channel.name) })),
)
const conflicted = ref(false)

const title = (item: Approval) => (item.version ? label({ id: item.version, label: item.label }) : t('reviews.request'))

const decided = (_data: unknown, { skill, data }: { skill: string; data: { decision: Decision } }) => ({
  key: data.decision === 'approved' ? 'reviews.done.approve' : 'reviews.done.reject',
  params: { uri: decodeURIComponent(skill) },
})
const deciding = reactive(ingest.useReviewVersion({ mutation: { meta: { invalidates: affected, success: decided } } }))
const clearing = reactive(ingest.useReviewVisibility({ mutation: { meta: { invalidates: affected, success: decided } } }))
const busy = computed(() => deciding.isPending || clearing.isPending)

function failed(error: unknown) {
  if ((error as ApiError).status === 409 && asking.value) {
    conflicted.value = true
    void client.invalidateQueries({ queryKey: ingest.getGetSkillQueryKey(key.value) })
  }
  form.setErrorMap({ onSubmit: { fields: violations(error) } })
}

const blank = (): Required<models.ingest.ReviewVisibilityBody> => ({ decision: 'approved', comment: '', versions: [] })

const form = useForm({
  defaultValues: blank(),
  validators: { onSubmit: models.ingest.ReviewVisibilityBody.required() },
  onSubmit: ({ value }) => {
    const item = selected.value
    if (!item) return
    const data = { decision: value.decision, comment: value.comment.trim() || undefined }
    const options = { onSuccess: () => (selected.value = null), onError: failed }
    if (item.version) deciding.mutate({ skill: key.value, version: item.version, data }, options)
    else clearing.mutate({ skill: key.value, data: { ...data, versions: data.decision === 'approved' ? value.versions : undefined } }, options)
  },
})
const chosen = form.useSelector((state) => state.values.versions)

watch(published, (list) => form.setFieldValue('versions', [...new Set([...chosen.value.filter((id) => list.some((item) => item.id === id)), ...list.filter((item) => item.channels.length).map((item) => item.id)])]))

function inspect(item: Approval) {
  form.reset(blank())
  deciding.reset()
  clearing.reset()
  conflicted.value = false
  file.value = ''
  selected.value = item
}

function decide(decision: Decision) {
  form.setFieldValue('decision', decision)
  void form.handleSubmit()
}

const comment = ({ value }: { value: string }) => (form.getFieldValue('decision') === 'rejected' && !value.trim() ? t('reviews.required') : undefined)
const pick = (list: string[], id: string, on: boolean) => (on ? [...list, id] : list.filter((item) => item !== id))

const action = (item: Approval) =>
  h('span', { class: 'flex items-center justify-end gap-2' }, [
    mine(item) ? h(Badge, { variant: 'gray' }, () => t('reviews.others')) : null,
    h(Button, { variant: 'outline', size: 'xs', onClick: () => inspect(item) }, () => t('reviews.review')),
  ])

const author = (id: string) => (id.includes(':') ? h('span', { class: 'text-muted-foreground' }, id) : h(Entity, { name: name(id), size: 'sm', class: 'max-w-48' }))

const column = columnHelper<Approval>()
const versionColumns = column.columns([
  column.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Skill, { uri: getValue(), domain: find(getValue())?.domain }) }),
  column.accessor('version', { header: () => t('term.version'), cell: ({ row }) => h('span', { title: row.original.version }, title(row.original)), meta: { class: 'font-mono text-xs' } }),
  column.accessor('visibility', { header: () => t('term.visibility'), cell: ({ getValue }) => h(Enum, { kind: 'visibility', value: getValue() }), meta: { from: '3xl' } }),
  column.accessor('created_by', { header: () => t('term.author'), cell: ({ getValue }) => author(getValue()), meta: { from: '4xl' } }),
  column.accessor('created_at', { header: () => t('term.submitted'), cell: ({ getValue }) => time(getValue()), meta: { muted: true } }),
  column.accessor('scan', { header: () => t('term.scan'), cell: ({ getValue }) => (getValue() ? h(Enum, { kind: 'verdict', value: getValue()!, dot: true }) : '—') }),
  column.display({ id: 'review', cell: ({ row }) => action(row.original) }),
])

const proposalColumns = column.columns([
  column.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Skill, { uri: getValue(), domain: find(getValue())?.domain }) }),
  column.accessor('visibility', { header: () => t('reviews.target'), cell: ({ getValue }) => h(Enum, { kind: 'visibility', value: getValue() }) }),
  column.accessor('created_by', { header: () => t('term.requester'), cell: ({ getValue }) => author(getValue()), meta: { from: '3xl' } }),
  column.accessor('created_at', { header: () => t('term.submitted'), cell: ({ getValue }) => time(getValue()), meta: { muted: true } }),
  column.display({ id: 'review', cell: ({ row }) => action(row.original) }),
])

const table = useDataTable({
  name: 'reviews',
  columns: computed(() => (search.value.tab === 'versions' ? versionColumns : proposalColumns)),
  data: computed(() => (search.value.tab === 'versions' ? pending.value : proposals.value)),
})

watch(() => search.value.tab, () => table.resetSorting(true))
</script>

<template>
  <Page :title="t('reviews.title')" :description="t('reviews.description')">
    <Strip :items="metrics" />

    <Board class="xl:grid-cols-3">
      <Panel class="xl:col-span-2" :title="t('reviews.waiting.title')" :description="t('reviews.waiting.description', { n: span })">
        <Skeleton v-if="queue.isPending.value" class="h-60 w-full" />
        <Notice v-else-if="!recent" :icon="ClipboardCheck" :description="t('reviews.waiting.empty', { n: span })" class="flex-1" />
        <Chart v-else :labels="labels" :titles="labels" :series="series" :format="(value) => n(value, 'integer')" :height="220" />
      </Panel>
      <Panel :title="t('reviews.scans.title')" :description="t('reviews.scans.description')">
        <Skeleton v-if="queue.isPending.value" class="h-60 w-full" />
        <Notice v-else-if="!pending.length" :icon="ScanSearch" :description="t('reviews.scans.empty')" class="flex-1" />
        <Donut v-else :parts="scans" pie />
      </Panel>
    </Board>

    <Panel :title="t(`shell.pages.${search.tab}`)" :description="t(`reviews.notes.${search.tab}`)" flush>
      <template #badges>
        <Badge v-if="counts[search.tab]" variant="count">{{ t(`reviews.count.${search.tab}`, { n: counts[search.tab] }, counts[search.tab]) }}</Badge>
      </template>
      <DataTable :table="table" :loading="queue.isPending.value">
        <template #filters>
          <Segments :model-value="search.tab" :options="segments" @update:model-value="(tab) => update({ tab })" />
        </template>
        <template #empty>
          <Problem v-if="queue.isError.value" :error="queue.error.value" @retry="queue.refetch()" />
          <Notice v-else :icon="ClipboardCheck" :description="t('reviews.empty')" />
        </template>
      </DataTable>
    </Panel>

    <Sheet :open="selected !== null" @update:open="(open) => !open && !busy && (selected = null)">
      <SheetContent class="w-full gap-0 sm:max-w-xl" :show-close-button="false">
        <Titlebar :title="selected ? t('reviews.sheet', { uri: short(selected.uri), version: title(selected) }) : ''" :description="selected ? t('reviews.sheetNote', { author: name(selected.created_by), time: time(selected.created_at) }) : ''" />
        <div v-if="selected" class="flex-1 space-y-6 overflow-y-auto p-4">
          <Alert v-if="authored">
            <AlertTitle>{{ t('reviews.others') }}</AlertTitle>
            <AlertDescription>{{ asking ? t('reviews.requestNote') : t('reviews.othersNote') }}</AlertDescription>
          </Alert>
          <template v-if="selected.version">
            <Problem v-if="version.isError.value" :error="version.error.value" @retry="version.refetch()" />
            <Skeleton v-else-if="!detail" class="h-40 w-full" />
            <template v-else>
              <section class="space-y-3">
                <h3 class="text-[13px] font-semibold">
                  {{ t('version.reviews') }}
                </h3>
                <Reviews :reviews="detail.reviews" />
              </section>
              <section class="space-y-3">
                <h3 class="text-[13px] font-semibold">
                  {{ t('version.files') }}
                </h3>
                <ItemGroup class="rounded-lg border">
                  <template v-for="(entry, index) in detail.manifest" :key="entry.path">
                    <ItemSeparator v-if="index" />
                    <Item size="sm" class="rounded-none px-3 py-2">
                      <ItemContent class="min-w-0">
                        <ItemTitle class="w-full">
                          <Button variant="link" size="xs" class="h-auto max-w-full justify-start p-0 font-mono text-xs font-normal" @click="file = entry.path">
                            <span class="truncate">{{ entry.path }}</span>
                          </Button>
                        </ItemTitle>
                      </ItemContent>
                      <ItemActions class="font-mono text-xs text-muted-foreground" :title="entry.digest">
                        {{ digest(entry.digest) }}
                      </ItemActions>
                    </Item>
                  </template>
                </ItemGroup>
                <Files v-if="selected?.version" v-model:file="file" :skill="short(selected.uri)" :version="selected.version" :files="detail.manifest" />
              </section>
            </template>
          </template>
          <form.Field v-else v-slot="{ field }" name="versions">
            <FieldSet class="gap-3" :data-invalid="field.state.meta.errors.length > 0 || undefined">
              <FieldLegend variant="label" class="mb-0 text-[13px] font-semibold">
                {{ t('reviews.versions') }}
              </FieldLegend>
              <FieldDescription class="text-xs">
                {{ t('reviews.versionsNote') }}
              </FieldDescription>
              <Alert v-if="conflicted" variant="destructive">
                <RefreshCw />
                <AlertTitle>{{ t('reviews.conflict') }}</AlertTitle>
                <AlertDescription>{{ t('reviews.conflictNote') }}</AlertDescription>
              </Alert>
              <Problem v-if="versions.isError.value" :error="versions.error.value" @retry="versions.refetch()" />
              <Skeleton v-else-if="versions.isPending.value" class="h-24 w-full" />
              <ItemGroup v-else-if="published.length" class="rounded-lg border">
                <template v-for="(item, index) in published" :key="item.id">
                  <ItemSeparator v-if="index" />
                  <Item size="sm" class="rounded-none px-3 py-2">
                    <ItemMedia>
                      <Checkbox
                        :id="`version-${item.id}`"
                        :model-value="field.state.value.includes(item.id)"
                        :disabled="item.channels.length > 0"
                        @update:model-value="(on) => field.handleChange(pick(field.state.value, item.id, on === true))"
                      />
                    </ItemMedia>
                    <ItemContent class="min-w-0">
                      <Label :for="`version-${item.id}`" class="truncate font-mono text-xs">{{ label(item) }}</Label>
                    </ItemContent>
                    <ItemActions>
                      <Enum v-for="channel in item.channels" :key="channel" kind="channel" :value="channel" />
                      <span class="font-mono text-xs text-muted-foreground" :title="item.id">{{ digest(item.id) }}</span>
                    </ItemActions>
                  </Item>
                </template>
              </ItemGroup>
              <Notice v-else :description="t('reviews.unpublished')" />
              <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
            </FieldSet>
          </form.Field>
          <form.Field v-slot="{ field }" name="comment" :validators="{ onSubmit: comment }">
            <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
              <FieldLabel :for="field.name">
                {{ t('reviews.comment') }}
              </FieldLabel>
              <Textarea :id="field.name" :model-value="field.state.value" rows="4" maxlength="2000" class="shadow-none" :aria-invalid="field.state.meta.errors.length > 0" @update:model-value="(value) => field.handleChange(String(value))" @blur="field.handleBlur" />
              <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
              <FieldDescription v-else>
                {{ t('reviews.commentHint') }}
              </FieldDescription>
            </Field>
          </form.Field>
        </div>
        <SheetFooter class="flex-row justify-end border-t">
          <Button v-if="!(authored && asking)" variant="outline" :disabled="busy" @click="decide('rejected')">
            {{ t('reviews.reject') }}
          </Button>
          <Button v-if="selected && !authored" :disabled="busy || (asking && !published.length)" @click="decide('approved')">
            <Spinner v-if="busy" />
            {{ t('reviews.approve') }}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  </Page>
</template>
