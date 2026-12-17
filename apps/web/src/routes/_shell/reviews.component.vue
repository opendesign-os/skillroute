<script setup lang="ts">
import type { ApiError } from '@skillroute/queries'
import { ClipboardCheck, RefreshCw } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Notice, Page, Panel, Segments, Strip, useDataTable } from '@skillroute/components'
import { useOptions, useTime } from '@skillroute/composables'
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
  Label,
  Sheet,
  SheetContent,
  SheetDescription,
  SheetFooter,
  SheetHeader,
  SheetTitle,
  Spinner,
  Textarea,
} from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { useQueryClient } from '@tanstack/vue-query'
import { computed, h, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Problem, Reviews, Uri } from '../../components'
import { useSearchParams } from '../../composables'
import { affected, digest, label, param, personal, short, subject } from '../../utils'

type Approval = models.ingest.Approval
type Decision = models.ingest.ReviewVersionBody['decision']

const { search, update } = useSearchParams('/_shell/reviews')

const { t, n } = useI18n()
const time = useTime()
const client = useQueryClient()

const tabs = useOptions('reviews.tabs', models.ReviewTab.options)

const queue = ingest.useListReviews()
const approvals = computed(() => queue.data.value?.approvals ?? [])
const pending = computed(() => approvals.value.filter((item) => item.version))
const proposals = computed(() => approvals.value.filter((item) => !item.version))
const mine = (item: Approval) => item.created_by === subject() && !personal(item.uri)

const waited = computed(() => {
  const times = approvals.value.map((item) => new Date(item.created_at).getTime())
  return times.length ? Math.max(0, Math.floor((Date.now() - Math.min(...times)) / 86_400_000)) : 0
})

const counts = computed<Record<models.ReviewTab, number>>(() => ({ versions: pending.value.length, visibility: proposals.value.length }))
const segments = computed(() => tabs.value.map((tab) => ({ ...tab, count: counts.value[tab.value] })))

const metrics = computed(() => [
  { label: t('reviews.metrics.versions'), value: n(pending.value.length, 'integer') },
  { label: t('reviews.metrics.visibility'), value: n(proposals.value.length, 'integer') },
  { label: t('reviews.metrics.failed'), value: n(pending.value.filter((item) => item.scan === 'fail').length, 'integer') },
  { label: t('reviews.metrics.oldest'), value: t('reviews.days', { n: waited.value }) },
])

const selected = ref<Approval | null>(null)
const key = computed(() => (selected.value ? param(selected.value.uri) : ''))
const asking = computed(() => Boolean(selected.value && !selected.value.version))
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
const chosen = ref<string[]>([])
const conflicted = ref(false)

watch(published, (list) => (chosen.value = [...new Set([...chosen.value.filter((id) => list.some((item) => item.id === id)), ...list.filter((item) => item.channels.length).map((item) => item.id)])]))

function toggle(id: string, on: boolean) {
  chosen.value = on ? [...chosen.value, id] : chosen.value.filter((item) => item !== id)
}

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

const form = useForm({
  defaultValues: { decision: 'approved' as Decision, comment: '' },
  onSubmit: ({ value }) => {
    const item = selected.value
    if (!item) return
    const data = { decision: value.decision, comment: value.comment.trim() || undefined }
    const options = { onSuccess: () => (selected.value = null), onError: failed }
    if (item.version) deciding.mutate({ skill: key.value, version: item.version, data }, options)
    else clearing.mutate({ skill: key.value, data: { ...data, versions: data.decision === 'approved' ? chosen.value : undefined } }, options)
  },
})

function inspect(item: Approval) {
  form.reset()
  deciding.reset()
  clearing.reset()
  chosen.value = []
  conflicted.value = false
  selected.value = item
}

function decide(decision: Decision) {
  form.setFieldValue('decision', decision)
  void form.handleSubmit()
}

const comment = ({ value }: { value: string }) => (form.getFieldValue('decision') === 'rejected' && !value.trim() ? t('reviews.required') : undefined)

const action = (item: Approval) =>
  h('span', { class: 'flex items-center justify-end gap-2' }, [
    mine(item) ? h(Badge, { variant: 'gray' }, () => t('reviews.others')) : null,
    h(Button, { variant: 'outline', size: 'xs', onClick: () => inspect(item) }, () => t('reviews.review')),
  ])

const column = columnHelper<Approval>()
const versionColumns = column.columns([
  column.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Uri, { uri: getValue() }) }),
  column.accessor('version', { header: () => t('term.version'), cell: ({ row }) => h('span', { title: row.original.version }, title(row.original)), meta: { class: 'font-mono text-xs' } }),
  column.accessor('visibility', { header: () => t('term.visibility'), cell: ({ getValue }) => h(Enum, { kind: 'visibility', value: getValue() }), meta: { from: '3xl' } }),
  column.accessor('created_by', { header: () => t('term.author'), meta: { muted: true, class: 'max-w-40 truncate', from: '4xl' } }),
  column.accessor('created_at', { header: () => t('term.submitted'), cell: ({ getValue }) => time(getValue()), meta: { muted: true } }),
  column.accessor('scan', { header: () => t('term.scan'), cell: ({ getValue }) => (getValue() ? h(Enum, { kind: 'verdict', value: getValue()!, dot: true }) : '—') }),
  column.display({ id: 'review', cell: ({ row }) => action(row.original) }),
])

const proposalColumns = column.columns([
  column.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Uri, { uri: getValue() }) }),
  column.accessor('visibility', { header: () => t('reviews.target'), cell: ({ getValue }) => h(Enum, { kind: 'visibility', value: getValue() }) }),
  column.accessor('created_by', { header: () => t('term.requester'), meta: { muted: true, class: 'max-w-40 truncate', from: '3xl' } }),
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

    <Panel :title="t(`shell.pages.${search.tab}`)" :description="t(`reviews.notes.${search.tab}`)" flush>
      <DataTable :table="table" :loading="queue.isPending.value">
        <template #filters>
          <Segments :model-value="search.tab" :options="segments" @update:model-value="(tab) => update({ tab })" />
        </template>
        <template #empty>
          <Problem v-if="queue.isError.value" :error="queue.error.value" @retry="queue.refetch()" />
          <Notice v-else :icon="ClipboardCheck" :description="t('reviews.empty')" class="border-0 bg-transparent p-4 shadow-none md:p-4" />
        </template>
      </DataTable>
    </Panel>

    <Sheet :open="selected !== null" @update:open="(open) => !open && !busy && (selected = null)">
      <SheetContent class="w-full gap-0 sm:max-w-xl">
        <SheetHeader class="border-b">
          <SheetTitle>{{ selected ? t('reviews.sheet', { uri: short(selected.uri), version: title(selected) }) : '' }}</SheetTitle>
          <SheetDescription>{{ selected ? t('reviews.sheetNote', { author: selected.created_by, time: time(selected.created_at) }) : '' }}</SheetDescription>
        </SheetHeader>
        <div v-if="selected" class="flex-1 space-y-6 overflow-y-auto p-4">
          <Alert v-if="mine(selected)">
            <AlertTitle>{{ t('reviews.others') }}</AlertTitle>
            <AlertDescription>{{ t('reviews.othersNote') }}</AlertDescription>
          </Alert>
          <template v-if="selected.version">
            <Problem v-if="version.isError.value" :error="version.error.value" @retry="version.refetch()" />
            <p v-else-if="!detail" class="py-6 text-center text-muted-foreground">
              {{ t('ui.loading') }}
            </p>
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
                <ul class="divide-y rounded-lg border">
                  <li v-for="file in detail.manifest" :key="file.path" class="flex items-center gap-3 px-3 py-2">
                    <span class="min-w-0 flex-1 truncate font-mono text-xs">{{ file.path }}</span>
                    <span class="font-mono text-xs text-muted-foreground" :title="file.digest">{{ digest(file.digest) }}</span>
                  </li>
                </ul>
              </section>
            </template>
          </template>
          <section v-else class="space-y-3">
            <h3 class="text-[13px] font-semibold">
              {{ t('reviews.versions') }}
            </h3>
            <p class="text-xs text-muted-foreground">
              {{ t('reviews.versionsNote') }}
            </p>
            <Alert v-if="conflicted" variant="destructive">
              <RefreshCw />
              <AlertTitle>{{ t('reviews.conflict') }}</AlertTitle>
              <AlertDescription>{{ t('reviews.conflictNote') }}</AlertDescription>
            </Alert>
            <Problem v-if="versions.isError.value" :error="versions.error.value" @retry="versions.refetch()" />
            <ul v-else-if="published.length" class="divide-y rounded-lg border">
              <li v-for="item in published" :key="item.id" class="flex items-center gap-3 px-3 py-2">
                <Checkbox :id="item.id" :model-value="chosen.includes(item.id)" :disabled="item.channels.length > 0" @update:model-value="(on) => toggle(item.id, on === true)" />
                <Label :for="item.id" class="min-w-0 flex-1 truncate font-mono text-xs">{{ label(item) }}</Label>
                <Enum v-for="name in item.channels" :key="name" kind="channel" :value="name" />
                <span class="font-mono text-xs text-muted-foreground" :title="item.id">{{ digest(item.id) }}</span>
              </li>
            </ul>
            <p v-else class="text-muted-foreground">
              {{ t('reviews.unpublished') }}
            </p>
          </section>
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
          <Button variant="outline" :disabled="busy" @click="decide('rejected')">
            {{ t('reviews.reject') }}
          </Button>
          <Button v-if="selected && !mine(selected)" :disabled="busy || (asking && !published.length)" @click="decide('approved')">
            <Spinner v-if="busy" />
            {{ t('reviews.approve') }}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  </Page>
</template>
