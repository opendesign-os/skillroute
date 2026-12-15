<script setup lang="ts">
import type { Approval } from '@skillroute/models/ingest'
import { columnHelper, DataTable, Page, Panel, Person, Strip } from '@skillroute/components'
import { useAgo, useOptions } from '@skillroute/composables'
import { ReviewTab } from '@skillroute/models'
import { invalid } from '@skillroute/queries'
import { useGetSkill, useGetVersion, useListReviews, useListVersions, useReviewVersion, useReviewVisibility } from '@skillroute/queries/ingest'
import { Badge } from '@skillroute/shadcn/components/badge'
import { Button } from '@skillroute/shadcn/components/button'
import { Field, FieldDescription, FieldError, FieldLabel } from '@skillroute/shadcn/components/field'
import { Sheet, SheetContent, SheetDescription, SheetFooter, SheetHeader, SheetTitle } from '@skillroute/shadcn/components/sheet'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { Tabs, TabsList, TabsTrigger } from '@skillroute/shadcn/components/tabs'
import { Textarea } from '@skillroute/shadcn/components/textarea'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Reviews, Uri } from '../../components'
import { useEmpty, useSearchParams, useSkills } from '../../composables'
import { digest, param, refresh, short, verdicts, versionOf, visibilities } from '../../utils'

const { search, update } = useSearchParams('/_shell/reviews')

const { t, n } = useI18n()
const ago = useAgo()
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
const title = (item: Approval) => (item.version ? versionOf({ id: item.version, label: item.label }) : t('reviews.change', { from: current(item.uri) ?? '', to: item.visibility }))

const comment = ref('')
const deciding = reactive(useReviewVersion({ mutation: { onSuccess: refresh } }))
const clearing = reactive(useReviewVisibility({ mutation: { onSuccess: refresh } }))
const busy = computed(() => deciding.isPending || clearing.isPending)
const error = computed(() => invalid(deciding.error ?? clearing.error)['body.comment'])

function inspect(item: Approval) {
  comment.value = ''
  deciding.reset()
  clearing.reset()
  selected.value = item
}

function decide(decision: 'approved' | 'rejected') {
  const item = selected.value
  if (!item) return
  const data = { decision, comment: comment.value.trim() || undefined }
  const options = {
    onSuccess: () => {
      toast.success(t(decision === 'approved' ? 'reviews.done.approve' : 'reviews.done.reject', { uri: short(item.uri) }))
      selected.value = null
    },
  }
  if (item.version) deciding.mutate({ skill: key.value, version: item.version, data }, options)
  else clearing.mutate({ skill: key.value, data: { ...data, versions: decision === 'approved' ? certifying.value.map((channel) => channel.version) : undefined } }, options)
}

const review = (item: Approval) => h(Button, { variant: 'outline', size: 'xs', onClick: () => inspect(item) }, () => t('reviews.review'))

const column = columnHelper<Approval>()
const versionColumns = column.columns([
  column.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Uri, { uri: getValue() }) }),
  column.accessor('version', { header: () => t('term.version'), cell: ({ row }) => h('span', { title: row.original.version }, title(row.original)), meta: { class: 'font-mono text-xs' } }),
  column.accessor('visibility', { header: () => t('term.visibility'), cell: ({ getValue }) => h(Badge, { variant: visibilities[getValue()] }, () => getValue()) }),
  column.accessor('created_by', { header: () => t('term.author'), cell: ({ getValue }) => h(Person, { name: getValue() }) }),
  column.accessor('created_at', { header: () => t('term.submitted'), cell: ({ getValue }) => ago(getValue()), meta: { muted: true } }),
  column.accessor('scan', { header: () => t('term.scan'), cell: ({ getValue }) => (getValue() ? h(Badge, { variant: verdicts[getValue()!], dot: true }, () => t(`verdict.${getValue()}`)) : '—') }),
  column.display({ id: 'review', cell: ({ row }) => review(row.original) }),
])

const proposalColumns = column.columns([
  column.accessor('uri', { header: () => t('term.skill'), cell: ({ getValue }) => h(Uri, { uri: getValue() }) }),
  column.accessor('visibility', {
    header: () => t('term.visibility'),
    cell: ({ row }) => {
      const from = current(row.original.uri)
      return h('span', { class: 'flex items-center gap-1.5' }, [
        from ? h(Badge, { variant: visibilities[from] }, () => from) : null,
        h('span', { class: 'text-muted-foreground' }, '→'),
        h(Badge, { variant: visibilities[row.original.visibility] }, () => row.original.visibility),
      ])
    },
  }),
  column.accessor('created_by', { header: () => t('term.requester'), cell: ({ getValue }) => h(Person, { name: getValue() }) }),
  column.accessor('created_at', { header: () => t('term.submitted'), cell: ({ getValue }) => ago(getValue()), meta: { muted: true } }),
  column.display({ id: 'review', cell: ({ row }) => review(row.original) }),
])
</script>

<template>
  <Page :title="t('reviews.title')" :description="t('reviews.description')">
    <Strip :items="metrics" />

    <Panel :title="t(`shell.pages.${search.tab}`)" :description="t(`reviews.notes.${search.tab}`)" flush>
      <DataTable v-if="search.tab === 'versions'" name="reviews.versions" :columns="versionColumns" :data="pending">
        <template #filters>
          <Tabs :model-value="search.tab" @update:model-value="(tab) => update({ tab: tab as ReviewTab })">
            <TabsList class="h-8">
              <TabsTrigger v-for="tab in tabs" :key="tab.value" :value="tab.value" class="px-2.5 text-xs">
                {{ tab.label }}
                <Badge variant="count">{{ n(counts[tab.value], 'integer') }}</Badge>
              </TabsTrigger>
            </TabsList>
          </Tabs>
        </template>
        <template #empty>
          {{ queue.isLoading.value || queue.isError.value ? empty(queue) : t('reviews.empty') }}
        </template>
      </DataTable>
      <DataTable v-else name="reviews.visibility" :columns="proposalColumns" :data="proposals">
        <template #filters>
          <Tabs :model-value="search.tab" @update:model-value="(tab) => update({ tab: tab as ReviewTab })">
            <TabsList class="h-8">
              <TabsTrigger v-for="tab in tabs" :key="tab.value" :value="tab.value" class="px-2.5 text-xs">
                {{ tab.label }}
                <Badge variant="count">{{ n(counts[tab.value], 'integer') }}</Badge>
              </TabsTrigger>
            </TabsList>
          </Tabs>
        </template>
        <template #empty>
          {{ queue.isLoading.value || queue.isError.value ? empty(queue) : t('reviews.empty') }}
        </template>
      </DataTable>
    </Panel>

    <Sheet :open="selected !== null" @update:open="(open) => !open && !busy && (selected = null)">
      <SheetContent class="w-full gap-0 sm:max-w-xl">
        <SheetHeader class="border-b">
          <SheetTitle>{{ selected ? t('reviews.sheet', { uri: short(selected.uri), version: title(selected) }) : '' }}</SheetTitle>
          <SheetDescription>{{ selected ? t('reviews.sheetDetail', { author: selected.created_by, time: ago(selected.created_at) }) : '' }}</SheetDescription>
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
                <Badge variant="blue">
                  {{ channel.name }}
                </Badge>
                <span class="min-w-0 flex-1 truncate font-mono text-xs">{{ channel.label }}</span>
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
