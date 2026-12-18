<script setup lang="ts">
import type { Tile } from '@skillroute/components'
import { PencilLine, Share2, SlidersHorizontal } from '@lucide/vue'
import { Notice, Page, Panel, Strip } from '@skillroute/components'
import { useLabel } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Badge, Button, Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemSeparator, ItemTitle, Skeleton, Switch, ToggleGroup, ToggleGroupItem } from '@skillroute/shadcn'
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Confirm, Problem } from '../../../components'
import { useMe } from '../../../composables'
import { Editor } from './-components'

interface Schema {
  type?: string
  enum?: string[]
  minimum?: number
  maximum?: number
}

interface Row {
  name: string
  schema: Schema
  value: unknown
  fallback: unknown
  origin: 'own' | 'inherited' | 'default'
  from: string
}

const { t, n } = useI18n()
const display = useLabel()
const { tenant, covers } = useMe()

const address = computed(() => tenant.value?.address ?? '')
const key = computed(() => encodeURIComponent(address.value))
const writable = computed(() => covers('iam.settings.write', address.value))

const registry = ingest.useGetRegistry()
const settings = ingest.useListSettings(key, { query: { enabled: () => Boolean(address.value) } })
const nodes = ingest.useListNodes()
const shares = ingest.useListBindings({ principal_type: 'node', limit: 100 })

const current = computed(() => new Map((settings.data.value?.settings ?? []).map((item) => [item.name, item])))
const places = computed(() => new Map((nodes.data.value?.nodes ?? []).map((node) => [node.id, node.address])))
const rows = computed<Row[]>(() =>
  (registry.data.value?.settings ?? [])
    .filter((item) => item.nodes.includes('tenant'))
    .map((item) => {
      const found = current.value.get(item.name)
      const node = found?.node_id ?? null
      return {
        name: item.name,
        schema: item.schema as Schema,
        value: found ? found.value : item.default,
        fallback: item.default,
        origin: node === null ? 'default' : node === tenant.value?.id ? 'own' : 'inherited',
        from: node === 1 ? t('settings.platform') : (places.value.get(node ?? 0) ?? ''),
      }
    }),
)

const inside = computed(() => {
  const root = tenant.value
  return new Set((nodes.data.value?.nodes ?? []).filter((node) => root && (node.id === root.id || node.path.startsWith(`${root.path}.`))).map((node) => String(node.id)))
})
const foreign = computed(() => (shares.data.value?.bindings ?? []).filter((item) => item.scope_type !== 'node' && item.scope_type !== 'relative' && inside.value.has(String(item.node_id)) && !inside.value.has(item.principal_id)))
const sharing = computed(() => String(current.value.get('skills.sharing')?.value ?? 'tenant'))

const count = (origin: Row['origin']) => rows.value.filter((row) => row.origin === origin).length
const tiles = computed<Tile[]>(() => {
  const slice = (label: string, value: number) => ({ label, value, detail: n(value, 'integer') })
  const altered = rows.value.filter((row) => JSON.stringify(row.value) !== JSON.stringify(row.fallback))
  const expiring = foreign.value.filter((item) => item.expires_at).length
  return [
    {
      label: t('settings.metrics.total'),
      icon: SlidersHorizontal,
      value: n(rows.value.length, 'integer'),
      detail: t('settings.metrics.totalNote'),
      parts: (['own', 'inherited', 'default'] as const).map((origin) => slice(t(`settings.metrics.${origin}`), count(origin))),
    },
    {
      label: t('settings.metrics.altered'),
      icon: PencilLine,
      value: n(altered.length, 'integer'),
      detail: t('settings.metrics.alteredNote'),
      parts: (['own', 'inherited'] as const).map((origin) => slice(t(`settings.metrics.${origin}`), altered.filter((row) => row.origin === origin).length)),
    },
    {
      label: t('settings.metrics.shares'),
      icon: Share2,
      value: `${n(foreign.value.length, 'integer')}${shares.data.value?.next ? '+' : ''}`,
      detail: display('settings.options', sharing.value),
      parts: [slice(t('share.forever'), foreign.value.length - expiring), slice(t('settings.metrics.expiring'), expiring)],
    },
  ]
})

const pending = ref<{ row: Row; value: unknown; restore: boolean } | null>(null)

const label = (name: string) => display('setting', name)
const enums: Record<string, string> = { 'skills.review': 'mode' }
const option = (row: Row, value: string) => display(enums[row.name] ?? 'settings.options', value)

const invalidates = [['nodes'], ['bindings']]
const put = reactive(ingest.usePutSetting({ mutation: { meta: { invalidates, success: (_data: unknown, variables: { name: string }) => ({ key: 'settings.saved', params: { name: label(variables.name) } }) } } }))
const reset = reactive(ingest.useDeleteSetting({ mutation: { meta: { invalidates, success: (_data: unknown, variables: { name: string }) => ({ key: 'settings.restored', params: { name: label(variables.name) } }) } } }))

const risky = (row: Row, value: unknown) => (row.name === 'skills.sharing' && row.value === 'external' && value === 'tenant') || (row.name === 'skills.personal' && row.value === true && value === false)

function commit(row: Row, value: unknown, restore: boolean) {
  const done = { onSuccess: () => (pending.value = null) }
  if (restore) reset.mutate({ node: key.value, name: row.name }, done)
  else put.mutate({ node: key.value, name: row.name, data: { value } }, done)
}

function change(row: Row, value: unknown) {
  if (risky(row, value)) pending.value = { row, value, restore: false }
  else commit(row, value, false)
}

function restore(row: Row) {
  if (risky(row, row.fallback)) pending.value = { row, value: row.fallback, restore: true }
  else commit(row, row.fallback, true)
}

const warning = computed(() => {
  const found = pending.value
  if (!found) return ''
  return found.row.name === 'skills.sharing' ? t('settings.confirm.sharing', foreign.value.length) : t('settings.confirm.personal')
})
const busy = computed(() => put.isPending || reset.isPending)
const loading = computed(() => registry.isPending.value || settings.isPending.value)
const failure = computed(() => registry.error.value ?? settings.error.value)
</script>

<template>
  <Page :title="t('settings.title')" :description="t('settings.description')">
    <Strip :items="tiles" />

    <Panel :title="t('settings.list')" :description="writable ? t('settings.note') : t('settings.readonly')" flush>
      <template #actions>
        <Badge variant="count">{{ n(rows.length, 'integer') }}</Badge>
      </template>
      <Problem v-if="failure" :error="failure" @retry="settings.refetch()" />
      <div v-else-if="loading" class="grid gap-3 px-5 pb-5">
        <Skeleton v-for="index in 4" :key="index" class="h-14 w-full" />
      </div>
      <Notice v-else-if="!rows.length" :icon="SlidersHorizontal" :description="t('settings.empty')" />
      <ItemGroup v-else class="border-t">
        <template v-for="(row, index) in rows" :key="row.name">
          <ItemSeparator v-if="index" />
          <Item class="flex-wrap rounded-none px-5 py-4">
            <ItemContent class="min-w-64">
              <ItemTitle>
                {{ label(row.name) }}
              </ItemTitle>
              <ItemDescription>{{ display('settings.notes', row.name) }}</ItemDescription>
              <div class="mt-1 flex flex-wrap items-center gap-2 text-xs">
                <Badge :variant="row.origin === 'own' ? 'blue' : 'outline'">
                  {{ row.origin === 'inherited' ? t('settings.inherited', { node: row.from }) : t(`settings.${row.origin}`) }}
                </Badge>
                <Button v-if="row.origin === 'own' && writable" variant="ghost" size="xs" :disabled="busy" @click="restore(row)">
                  {{ t('settings.reset') }}
                </Button>
              </div>
            </ItemContent>
            <ItemActions class="flex-wrap">
              <ToggleGroup
                v-if="row.schema.enum"
                type="single"
                variant="segment"
                :spacing="1"
                :model-value="String(row.value)"
                :disabled="!writable || busy"
                :aria-label="label(row.name)"
                @update:model-value="(value) => value && value !== row.value && change(row, value)"
              >
                <ToggleGroupItem v-for="choice in row.schema.enum" :key="choice" :value="choice">
                  {{ option(row, choice) }}
                </ToggleGroupItem>
              </ToggleGroup>
              <Switch v-else-if="row.schema.type === 'boolean'" :model-value="row.value === true" :disabled="!writable || busy" :aria-label="label(row.name)" @update:model-value="(on) => change(row, on)" />
              <Editor v-else :node="key" :name="row.name" :label="label(row.name)" :schema="row.schema" :value="row.value" :disabled="!writable" />
            </ItemActions>
          </Item>
        </template>
      </ItemGroup>
    </Panel>

    <Confirm
      :open="pending !== null"
      :title="pending ? t('settings.confirm.title', { name: label(pending.row.name) }) : ''"
      :description="warning"
      :action="t('ui.confirm')"
      :busy="busy"
      @update:open="pending = null"
      @confirm="pending && commit(pending.row, pending.value, pending.restore)"
    />
  </Page>
</template>
