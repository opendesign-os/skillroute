<script setup lang="ts">
import { Inbox } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Notice, Page, Panel, Segments, useDataTable } from '@skillroute/components'
import { useOptions, useTime } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest } from '@skillroute/queries'
import { Button } from '@skillroute/shadcn'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Confirm, Problem } from '../../../components'
import { useDirectory, useMe, useSearchParams } from '../../../composables'
import { Decide, useRequestText } from './-components'

type Request = models.ingest.Request

const { search, update } = useSearchParams('/_shell/requests/')

const { t } = useI18n()
const time = useTime()
const { name } = useDirectory()
const { member } = useMe()
const { object, content } = useRequestText()
const tabs = useOptions('requests.tabs', models.RequestsTab.options)

const pending = ingest.useListRequests({ status: 'pending', limit: 100 })
const own = ingest.useListRequests(() => ({ member_id: member.value?.id, limit: 100 }), { query: { enabled: () => Boolean(member.value) } })
const decisions = computed(() => (pending.data.value?.requests ?? []).filter((item) => item.member_id !== member.value?.id))
const mine = computed(() => own.data.value?.requests ?? [])
const query = computed(() => (search.value.tab === 'decide' ? pending : own))

const segments = computed(() => tabs.value.map((tab) => ({ ...tab, count: tab.value === 'decide' ? decisions.value.length : mine.value.filter((item) => item.status === 'pending').length })))

const deciding = ref<Request | null>(null)
const withdrawing = ref<Request | null>(null)
const cancel = reactive(ingest.useCancelRequest({ mutation: { meta: { invalidates: [['requests']], success: { key: 'requests.cancelled' } } } }))

function withdraw() {
  const found = withdrawing.value
  if (found) cancel.mutate({ request: found.id, data: {} }, { onSuccess: () => (withdrawing.value = null) })
}

const days = (value: string) => Math.max(0, Math.ceil((Date.parse(value) - Date.now()) / 86_400_000))

const column = columnHelper<Request>()
const columns = computed(() =>
  column.columns([
    ...(search.value.tab === 'decide' ? [column.accessor('member_id', { header: () => t('requests.member'), cell: ({ getValue }) => name(getValue()) })] : []),
    column.accessor('type', { header: () => t('term.type'), cell: ({ getValue }) => t(`request.${getValue()}`) }),
    column.display({ id: 'object', header: () => t('requests.object'), cell: ({ row }) => h('span', { class: 'font-medium' }, object(row.original)) }),
    column.display({ id: 'content', header: () => t('requests.content'), cell: ({ row }) => content(row.original) || '—', meta: { from: '3xl' } }),
    column.accessor('reason', { header: () => t('requests.reason'), cell: ({ getValue }) => h('span', { class: 'block max-w-64 truncate', title: getValue() }, getValue() || '—'), meta: { muted: true, from: '4xl' } }),
    column.accessor('created_at', { header: () => t('term.submitted'), cell: ({ getValue }) => time(getValue()), meta: { muted: true } }),
    column.accessor('status', {
      header: () => t('term.status'),
      cell: ({ row }) =>
        h('span', { class: 'flex flex-col items-start gap-0.5' }, [
          h(Enum, { kind: 'status', value: row.original.status, dot: true }),
          row.original.status === 'pending' ? h('span', { class: 'text-xs text-muted-foreground' }, t('requests.expires', { n: days(row.original.expires_at) })) : null,
          row.original.comment ? h('span', { class: 'max-w-48 truncate text-xs text-muted-foreground', title: row.original.comment }, row.original.comment) : null,
        ]),
    }),
    column.display({
      id: 'actions',
      cell: ({ row }) =>
        h('span', { class: 'flex justify-end' }, [
          search.value.tab === 'decide'
            ? h(Button, { variant: 'outline', size: 'xs', onClick: () => (deciding.value = row.original) }, () => t('requests.decide'))
            : row.original.status === 'pending'
              ? h(Button, { variant: 'ghost', size: 'xs', onClick: () => (withdrawing.value = row.original) }, () => t('requests.withdraw'))
              : null,
        ]),
    }),
  ]),
)

const table = useDataTable({ columns, data: computed(() => (search.value.tab === 'decide' ? decisions.value : mine.value)) })
</script>

<template>
  <Page :title="t('requests.title')" :description="t('requests.description')">
    <Panel :title="t(`requests.tabs.${search.tab}`)" :description="t(`requests.notes.${search.tab}`)" flush>
      <DataTable :table="table" :loading="query.isPending.value">
        <template #filters>
          <Segments :model-value="search.tab" :options="segments" @update:model-value="(tab) => update({ tab })" />
        </template>
        <template #empty>
          <Problem v-if="query.isError.value" :error="query.error.value" @retry="query.refetch()" />
          <Notice v-else :icon="Inbox" :description="t(`requests.empty.${search.tab}`)" class="border-0 bg-transparent p-4 shadow-none md:p-4" />
        </template>
      </DataTable>
    </Panel>

    <Decide v-model:request="deciding" />
    <Confirm
      :open="withdrawing !== null"
      :title="t('requests.withdrawTitle')"
      :description="t('requests.withdrawNote')"
      :action="t('requests.withdraw')"
      :busy="cancel.isPending"
      @update:open="withdrawing = null"
      @confirm="withdraw"
    />
  </Page>
</template>
