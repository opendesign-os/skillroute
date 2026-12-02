<script setup lang="ts">
import type { Pending, Proposal } from '../../utils'
import { ClipboardCheck, Eye, Hourglass, ShieldAlert } from '@lucide/vue'
import { columnHelper, DataTable, Metric, Page, Panel, Person, Segment, Tag } from '@skillroute/components'
import { useAgo, useOptions } from '@skillroute/composables'
import { ReviewTab } from '@skillroute/models'
import { invalid } from '@skillroute/queries'
import { Button } from '@skillroute/shadcn/components/button'
import { Field, FieldDescription, FieldError, FieldLabel } from '@skillroute/shadcn/components/field'
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from '@skillroute/shadcn/components/sheet'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { Textarea } from '@skillroute/shadcn/components/textarea'
import { useMutation } from '@tanstack/vue-query'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Reviews, Uri } from '../../components'
import { useSearchParams } from '../../composables'
import { detailOf, detailOfVersion, digest, labelOf, now, pending as queue, proposals as requests, reviewable, short, store, verdicts, visibilities } from '../../utils'

const { search, update } = useSearchParams('/_shell/reviews')

const { t, n } = useI18n()
const ago = useAgo(() => now)

const tabs = useOptions('reviews.tabs', ReviewTab.options)

const pending = computed(() => queue().filter((item) => reviewable(item.visibility)))
const proposals = computed(() => requests())

const waited = computed(() => {
  const times = [...pending.value, ...proposals.value].map((item) => new Date(item.created_at).getTime())
  return times.length ? Math.max(0, Math.floor((now.getTime() - Math.min(...times)) / 86400000)) : 0
})

const metrics = computed(() => [
  { label: t('reviews.metrics.versions'), icon: ClipboardCheck, value: n(pending.value.length, 'integer') },
  { label: t('reviews.metrics.visibility'), icon: Eye, value: n(proposals.value.length, 'integer') },
  { label: t('reviews.metrics.failed'), icon: ShieldAlert, value: n(pending.value.filter((item) => item.scan === 'fail').length, 'integer') },
  { label: t('reviews.metrics.oldest'), icon: Hourglass, value: n(waited.value, 'integer'), suffix: t('reviews.days') },
])

interface Selection {
  uri: string
  version?: string
  title: string
  author: string
  at: string
}

const selected = ref<Selection | null>(null)
const detail = computed(() => (selected.value?.version ? detailOfVersion(selected.value.uri, selected.value.version) : undefined))
const certifying = computed(() => (selected.value && !selected.value.version ? (detailOf(selected.value.uri)?.channels ?? []) : []))
const comment = ref('')
const version = reactive(useMutation({ mutationFn: store.reviewVersion }))
const visibility = reactive(useMutation({ mutationFn: store.reviewVisibility }))
const busy = computed(() => version.isPending || visibility.isPending)
const error = computed(() => invalid(version.error ?? visibility.error)['body.comment'])

function inspect(selection: Selection) {
  comment.value = ''
  version.reset()
  visibility.reset()
  selected.value = selection
}

function decide(decision: 'approved' | 'rejected') {
  const item = selected.value
  if (!item) return
  const skill = short(item.uri)
  const data = { decision, comment: comment.value.trim() || undefined }
  const options = {
    onSuccess: () => {
      toast.success(t(decision === 'approved' ? 'reviews.done.approve' : 'reviews.done.reject', { uri: skill }))
      selected.value = null
    },
  }
  if (item.version) version.mutate({ skill, version: item.version, data }, options)
  else visibility.mutate({ skill, data: { ...data, versions: certifying.value.map((channel) => channel.version) } }, options)
}

const review = (selection: Selection) => h(Button, { variant: 'outline', size: 'xs', onClick: () => inspect(selection) }, () => t('reviews.review'))

const versionColumn = columnHelper<Pending>()
const versionColumns = versionColumn.columns([
  versionColumn.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Uri, { uri: getValue() }) }),
  versionColumn.accessor('version', { header: () => t('term.version'), cell: ({ row }) => labelOf(row.original.uri, row.original.version), meta: { mono: true } }),
  versionColumn.accessor('visibility', { header: () => t('term.visibility'), cell: ({ getValue }) => h(Tag, { tone: visibilities[getValue()] }, () => getValue()) }),
  versionColumn.accessor('author', { header: () => t('term.author'), cell: ({ getValue }) => h(Person, { name: getValue() }) }),
  versionColumn.accessor('created_at', { header: () => t('term.submitted'), cell: ({ getValue }) => ago(getValue()), meta: { muted: true } }),
  versionColumn.accessor('scan', { header: () => t('term.scan'), cell: ({ getValue }) => h(Tag, { tone: verdicts[getValue()], dot: true }, () => t(`verdict.${getValue()}`)) }),
  versionColumn.display({
    id: 'review',
    cell: ({ row }) => review({ uri: row.original.uri, version: row.original.version, title: labelOf(row.original.uri, row.original.version), author: row.original.author, at: row.original.created_at }),
  }),
])

const proposalColumn = columnHelper<Proposal>()
const proposalColumns = proposalColumn.columns([
  proposalColumn.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Uri, { uri: getValue() }) }),
  proposalColumn.accessor('to', {
    header: () => t('term.visibility'),
    cell: ({ row }) =>
      h('span', { class: 'flex items-center gap-1.5' }, [
        h(Tag, { tone: visibilities[row.original.from] }, () => row.original.from),
        h('span', { class: 'text-muted-foreground' }, '→'),
        h(Tag, { tone: visibilities[row.original.to as keyof typeof visibilities] }, () => row.original.to),
      ]),
  }),
  proposalColumn.accessor('requester', { header: () => t('term.requester'), cell: ({ getValue }) => h(Person, { name: getValue() }) }),
  proposalColumn.accessor('created_at', { header: () => t('term.submitted'), cell: ({ getValue }) => ago(getValue()), meta: { muted: true } }),
  proposalColumn.display({
    id: 'channels',
    header: () => t('term.channels'),
    cell: ({ row }) => h('span', { class: 'flex gap-1' }, (detailOf(row.original.uri)?.channels ?? []).map((channel) => h(Tag, { tone: 'blue' }, () => `${channel.name} ${labelOf(row.original.uri, channel.version)}`))),
  }),
  proposalColumn.display({
    id: 'review',
    cell: ({ row }) => review({ uri: row.original.uri, title: t('reviews.change', { from: row.original.from, to: row.original.to }), author: row.original.requester, at: row.original.created_at }),
  }),
])
</script>

<template>
  <Page :title="t('reviews.title')" :description="t('reviews.description')">
    <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
      <Metric v-for="metric in metrics" :key="metric.label" v-bind="metric" />
    </div>

    <Panel :title="t(`shell.pages.${search.tab}`)" flush>
      <template #actions>
        <span class="hidden text-xs text-muted-foreground lg:inline">{{ t(`reviews.notes.${search.tab}`) }}</span>
        <Segment :model-value="search.tab" :options="tabs" :label="t('term.kind')" @update:model-value="(tab) => update({ tab })" />
      </template>
      <DataTable v-if="search.tab === 'versions'" :columns="versionColumns" :data="pending">
        <template #empty>
          {{ t('reviews.empty') }}
        </template>
      </DataTable>
      <DataTable v-else :columns="proposalColumns" :data="proposals">
        <template #empty>
          {{ t('reviews.empty') }}
        </template>
      </DataTable>
    </Panel>

    <Sheet :open="selected !== null" @update:open="(open) => !open && !busy && (selected = null)">
      <SheetContent class="w-full gap-0 sm:max-w-xl">
        <SheetHeader class="border-b">
          <SheetTitle>{{ selected ? t('reviews.sheet', { uri: short(selected.uri), version: selected.title }) : '' }}</SheetTitle>
          <SheetDescription>{{ selected ? t('reviews.sheetDetail', { author: selected.author, time: ago(selected.at) }) : '' }}</SheetDescription>
        </SheetHeader>
        <div v-if="selected" class="flex-1 space-y-6 overflow-y-auto p-4">
          <template v-if="detail">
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
          <section v-else class="space-y-3">
            <h3 class="text-[13px] font-semibold">
              {{ t('reviews.versions') }}
            </h3>
            <ul v-if="certifying.length" class="divide-y rounded-lg border">
              <li v-for="channel in certifying" :key="channel.name" class="flex items-center gap-3 px-3 py-2">
                <Tag tone="blue">
                  {{ channel.name }}
                </Tag>
                <span class="min-w-0 flex-1 truncate font-mono text-xs">{{ labelOf(selected.uri, channel.version) }}</span>
                <span class="font-mono text-xs text-muted-foreground" :title="channel.version">{{ digest(channel.version) }}</span>
              </li>
            </ul>
            <p v-else class="text-muted-foreground">
              {{ t('skill.unpointed') }}
            </p>
          </section>
          <Field>
            <FieldLabel for="comment">
              {{ t('reviews.comment') }}
            </FieldLabel>
            <Textarea id="comment" v-model="comment" rows="4" class="shadow-none" />
            <FieldError v-if="error" :errors="[error]" />
            <FieldDescription v-else>
              {{ t('reviews.commentHint') }}
            </FieldDescription>
          </Field>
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
