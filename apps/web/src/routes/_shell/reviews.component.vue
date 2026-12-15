<script setup lang="ts">
import type { Approval } from '@skillroute/models/ingest'
import { columnHelper, DataTable, Enum, Page, Panel, Person, Segments, Strip, useDataTable } from '@skillroute/components'
import { useOptions, useTime } from '@skillroute/composables'
import { ReviewTab } from '@skillroute/models'
import { Decision } from '@skillroute/models/ingest'
import { violations } from '@skillroute/queries'
import { useGetSkill, useGetVersion, useListReviews, useListVersions, useReviewVersion, useReviewVisibility } from '@skillroute/queries/ingest'
import { Button } from '@skillroute/shadcn/components/button'
import { Field, FieldDescription, FieldError, FieldLabel } from '@skillroute/shadcn/components/field'
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from '@skillroute/shadcn/components/sheet'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { Textarea } from '@skillroute/shadcn/components/textarea'
import { useForm } from '@tanstack/vue-form'
import { computed, h, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { Reviews, Uri } from '../../components'
import { useEmpty, useSearchParams, useSkills } from '../../composables'
import { affected, digest, param, short, versionOf } from '../../utils'

const { search, update } = useSearchParams('/_shell/reviews')

const { t, n } = useI18n()
const time = useTime()
const empty = useEmpty()
const catalog = useSkills()

const tabs = useOptions('reviews.tabs', ReviewTab.options)

const queue = useListReviews()
const approvals = computed(() => queue.data.value?.approvals ?? [])
const pending = computed(() => approvals.value.filter((item) => item.version))
const proposals = computed(() => approvals.value.filter((item) => !item.version))
const current = (uri: string) => catalog.data.value?.find((skill) => skill.uri === uri)?.visibility

const waited = computed(() => {
  const times = approvals.value.map((item) => new Date(item.created_at).getTime())
  return times.length ? Math.max(0, Math.floor((Date.now() - Math.min(...times)) / 86400000)) : 0
})

const counts = computed<Record<ReviewTab, number>>(() => ({ versions: pending.value.length, visibility: proposals.value.length }))
const segments = computed(() => tabs.value.map((tab) => ({ ...tab, count: counts.value[tab.value] })))

const metrics = computed(() => [
  { label: t('reviews.metrics.versions'), value: n(pending.value.length, 'integer') },
  { label: t('reviews.metrics.visibility'), value: n(proposals.value.length, 'integer') },
  { label: t('reviews.metrics.failed'), value: n(pending.value.filter((item) => item.scan === 'fail').length, 'integer') },
  { label: t('reviews.metrics.oldest'), value: `${n(waited.value, 'integer')} ${t('reviews.days')}` },
])

const selected = ref<Approval | null>(null)
const key = computed(() => (selected.value ? param(selected.value.uri) : ''))
const asking = computed(() => Boolean(selected.value && !selected.value.version))
const version = useGetVersion(key, () => selected.value?.version ?? '', { query: { enabled: () => Boolean(selected.value?.version) } })
const skill = useGetSkill(key, { query: { enabled: asking } })
const versions = useListVersions(key, { query: { enabled: asking } })
const detail = computed(() => (selected.value?.version ? version.data.value : undefined))
const certifying = computed(() =>
  asking.value
    ? (skill.data.value?.channels ?? []).map((channel) => {
        const found = versions.data.value?.versions.find((item) => item.id === channel.version)
        return { ...channel, label: found ? versionOf(found) : digest(channel.version) }
      })
    : [],
)
const label = (visibility?: Approval['visibility']) => (visibility ? t(`visibility.${visibility}`) : '')
const title = (item: Approval) => (item.version ? versionOf({ id: item.version, label: item.label }) : t('reviews.change', { from: label(current(item.uri)), to: label(item.visibility) }))

const decided = (_data: unknown, { skill, data }: { skill: string; data: Decision }) => ({
  key: data.decision === 'approved' ? 'reviews.done.approve' : 'reviews.done.reject',
  params: { uri: decodeURIComponent(skill) },
})
const deciding = reactive(useReviewVersion({ mutation: { meta: { invalidates: affected, success: decided } } }))
const clearing = reactive(useReviewVisibility({ mutation: { meta: { invalidates: affected, success: decided } } }))
const busy = computed(() => deciding.isPending || clearing.isPending)

const form = useForm({
  defaultValues: { decision: 'approved', comment: '' } as Decision,
  validators: { onSubmit: Decision },
  onSubmit: ({ value }) => {
    const item = selected.value
    if (!item) return
    const data = { decision: value.decision, comment: value.comment?.trim() || undefined }
    const options = { onSuccess: () => (selected.value = null), onError: (error: unknown) => form.setErrorMap({ onSubmit: { fields: violations(error) } }) }
    if (item.version) deciding.mutate({ skill: key.value, version: item.version, data }, options)
    else clearing.mutate({ skill: key.value, data: { ...data, versions: data.decision === 'approved' ? certifying.value.map((channel) => channel.version) : undefined } }, options)
  },
})

function inspect(item: Approval) {
  form.reset()
  deciding.reset()
  clearing.reset()
  selected.value = item
}

function decide(decision: Decision['decision']) {
  form.setFieldValue('decision', decision)
  void form.handleSubmit()
}

const review = (item: Approval) => h(Button, { variant: 'outline', size: 'xs', onClick: () => inspect(item) }, () => t('reviews.review'))

const column = columnHelper<Approval>()
const versionColumns = column.columns([
  column.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Uri, { uri: getValue() }) }),
  column.accessor('version', { header: () => t('term.version'), cell: ({ row }) => h('span', { title: row.original.version }, title(row.original)), meta: { class: 'font-mono text-xs' } }),
  column.accessor('visibility', { header: () => t('term.visibility'), cell: ({ getValue }) => h(Enum, { kind: 'visibility', value: getValue() }) }),
  column.accessor('created_by', { header: () => t('term.author'), cell: ({ getValue }) => h(Person, { name: getValue() }) }),
  column.accessor('created_at', { header: () => t('term.submitted'), cell: ({ getValue }) => time(getValue()), meta: { muted: true } }),
  column.accessor('scan', { header: () => t('term.scan'), cell: ({ getValue }) => (getValue() ? h(Enum, { kind: 'verdict', value: getValue()!, dot: true }) : '—') }),
  column.display({ id: 'review', cell: ({ row }) => review(row.original) }),
])

const proposalColumns = column.columns([
  column.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Uri, { uri: getValue() }) }),
  column.accessor('visibility', {
    header: () => t('term.visibility'),
    cell: ({ row }) => {
      const from = current(row.original.uri)
      return h('span', { class: 'flex items-center gap-1.5' }, [
        from ? h(Enum, { kind: 'visibility', value: from }) : null,
        h('span', { class: 'text-muted-foreground' }, '→'),
        h(Enum, { kind: 'visibility', value: row.original.visibility }),
      ])
    },
  }),
  column.accessor('created_by', { header: () => t('term.requester'), cell: ({ getValue }) => h(Person, { name: getValue() }) }),
  column.accessor('created_at', { header: () => t('term.submitted'), cell: ({ getValue }) => time(getValue()), meta: { muted: true } }),
  column.display({ id: 'review', cell: ({ row }) => review(row.original) }),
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
      <DataTable :table="table" :message="queue.isLoading.value || queue.isError.value ? empty(queue) : t('reviews.empty')">
        <template #filters>
          <Segments :model-value="search.tab" :options="segments" @update:model-value="(tab) => update({ tab })" />
        </template>
      </DataTable>
    </Panel>

    <Sheet :open="selected !== null" @update:open="(open) => !open && !busy && (selected = null)">
      <SheetContent class="w-full gap-0 sm:max-w-xl">
        <SheetHeader class="border-b">
          <SheetTitle>{{ selected ? t('reviews.sheet', { uri: short(selected.uri), version: title(selected) }) : '' }}</SheetTitle>
          <SheetDescription>{{ selected ? t('reviews.sheetDetail', { author: selected.created_by, time: time(selected.created_at) }) : '' }}</SheetDescription>
        </SheetHeader>
        <div v-if="selected" class="flex-1 space-y-6 overflow-y-auto p-4">
          <template v-if="selected.version">
            <p v-if="!detail" class="py-6 text-center text-muted-foreground">
              {{ empty(version) }}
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
            <p v-if="!skill.data.value" class="text-muted-foreground">
              {{ empty(skill) }}
            </p>
            <ul v-else-if="certifying.length" class="divide-y rounded-lg border">
              <li v-for="channel in certifying" :key="channel.name" class="flex items-center gap-3 px-3 py-2">
                <Enum kind="channel" :value="channel.name" />
                <span class="min-w-0 flex-1 truncate font-mono text-xs">{{ channel.label }}</span>
                <span class="font-mono text-xs text-muted-foreground" :title="channel.version">{{ digest(channel.version) }}</span>
              </li>
            </ul>
            <p v-else class="text-muted-foreground">
              {{ t('skill.unpointed') }}
            </p>
          </section>
          <form.Field v-slot="{ field }" name="comment">
            <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
              <FieldLabel :for="field.name">
                {{ t('reviews.comment') }}
              </FieldLabel>
              <Textarea :id="field.name" :model-value="field.state.value" rows="4" class="shadow-none" :aria-invalid="field.state.meta.errors.length > 0" @update:model-value="(value) => field.handleChange(String(value))" @blur="field.handleBlur" />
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
          <Button :disabled="busy" @click="decide('approved')">
            <Spinner v-if="busy" />
            {{ t('reviews.approve') }}
          </Button>
        </SheetFooter>
      </SheetContent>
    </Sheet>
  </Page>
</template>
