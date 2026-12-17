<script setup lang="ts">
import type * as models from '@skillroute/models'
import { ListChecks, Trash2 } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Notice, Page, Panel, Picker, Strip, useDataTable } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Button, Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemTitle } from '@skillroute/shadcn'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Confirm, Problem } from '../../components'
import { chosen, ordered, useRules } from '../../composables'
import { affected } from '../../utils'

type Rule = models.ingest.Rule
type Tier = Rule['tier']

const { t, n } = useI18n()
const { principal, target } = useRules()
const tiers = useOptions('tier', ['required', 'enabled', 'optional', 'blocked'] as const)

const list = ingest.useListAvailability()
const rules = computed(() => ordered((list.data.value?.rules ?? []).filter((rule) => !chosen(rule))))
const scoped = computed(() => rules.value.filter((rule) => !rule.target.startsWith('source:')))
const sources = computed(() =>
  (['public', 'shared'] as const).map((source) => {
    const matched = rules.value.filter((rule) => rule.target === `source:${source}`)
    const tenant = matched.find((rule) => rule.principal.startsWith('node:'))
    return { source, tenant, groups: matched.filter((rule) => rule !== tenant), fallback: (source === 'public' ? 'enabled' : 'blocked') as Tier }
  }),
)

const metrics = computed(() => [
  { label: t('availability.metrics.rules'), value: n(scoped.value.length, 'integer') },
  { label: t('availability.metrics.groups'), value: n(rules.value.filter((rule) => rule.principal.startsWith('group:')).length, 'integer') },
  { label: t('availability.metrics.whitelist'), value: t(sources.value[0]?.tenant?.tier === 'blocked' ? 'availability.metrics.on' : 'availability.metrics.off') },
])

const save = reactive(ingest.useSetAvailability({ mutation: { meta: { invalidates: affected } } }))
const drop = reactive(ingest.useDeleteAvailability({ mutation: { meta: { invalidates: affected } } }))

const pending = ref<{ rule: Rule; tier: Tier } | null>(null)

function put(rule: Rule, tier: Tier, undo = true) {
  save.mutate({ data: { principal: rule.principal, target: rule.target, tier } }, {
    onSuccess: () => {
      pending.value = null
      if (!undo) return
      toast.success(t('availability.changed', { target: target(rule), tier: t(`tier.${tier}`) }), { action: { label: t('ui.undo'), onClick: () => put(rule, rule.tier, false) } })
    },
  })
}

function change(rule: Rule, tier: Tier) {
  if (tier === rule.tier) return
  if (tier === 'blocked' || tier === 'required') pending.value = { rule, tier }
  else put(rule, tier)
}

function remove(rule: Rule) {
  drop.mutate({ id: rule.id }, {
    onSuccess: () => toast.success(t('availability.removed', { target: target(rule) }), { action: { label: t('ui.undo'), onClick: () => put(rule, rule.tier, false) } }),
  })
}

const column = columnHelper<Rule>()
const columns = column.columns([
  column.accessor('principal', { header: () => t('availability.principal'), cell: ({ row }) => principal(row.original), enableSorting: false }),
  column.accessor('target', { header: () => t('availability.target'), cell: ({ row }) => h('span', { class: 'font-medium' }, target(row.original)), enableSorting: false }),
  column.accessor('tier', {
    header: () => t('term.tier'),
    cell: ({ row }) => h(Picker, { modelValue: row.original.tier, options: tiers.value, label: t('term.tier'), class: 'w-32', disabled: save.isPending, 'onUpdate:modelValue': (tier: string) => change(row.original, tier as Tier) }),
    enableSorting: false,
  }),
  column.display({
    id: 'actions',
    cell: ({ row }) => h('span', { class: 'flex justify-end' }, [h(Button, { variant: 'ghost', size: 'icon-xs', class: 'text-bad hover:text-bad', disabled: drop.isPending, 'aria-label': t('ui.remove'), onClick: () => remove(row.original) }, () => h(Trash2))]),
  }),
])

const table = useDataTable({ columns, data: scoped })
</script>

<template>
  <Page :title="t('availability.title')" :description="t('availability.description')">
    <Strip :items="metrics" />

    <Panel :title="t('availability.sources')" :description="t('availability.sourcesNote')">
      <Problem v-if="list.isError.value" :error="list.error.value" @retry="list.refetch()" />
      <ItemGroup v-else class="-mx-2 gap-0.5">
        <Item v-for="item in sources" :key="item.source" size="sm" class="items-start px-2 py-3">
          <ItemContent class="min-w-0 gap-1">
            <ItemTitle>{{ t(`source.${item.source}`) }}</ItemTitle>
            <ItemDescription class="text-xs">
              {{ t(`availability.explain.${item.source}`) }}
            </ItemDescription>
            <div v-if="item.groups.length" class="flex flex-wrap gap-x-4 gap-y-1 pt-1 text-xs">
              <span v-for="rule in item.groups" :key="rule.id" class="flex items-center gap-1.5">
                <span class="text-muted-foreground">{{ principal(rule) }}</span>
                <Enum kind="tier" :value="rule.tier" />
              </span>
            </div>
          </ItemContent>
          <ItemActions class="flex-col items-end gap-1">
            <Picker v-if="item.tenant" :model-value="item.tenant.tier" :options="tiers" :label="t('term.tier')" class="w-32" :disabled="save.isPending" @update:model-value="(tier) => change(item.tenant!, tier)" />
            <template v-else>
              <Enum kind="tier" :value="item.fallback" />
              <span class="text-xs text-muted-foreground">{{ t('availability.default') }}</span>
            </template>
          </ItemActions>
        </Item>
      </ItemGroup>
    </Panel>

    <Panel :title="t('availability.rules')" :description="t('availability.rulesNote')" flush>
      <DataTable :table="table" :loading="list.isPending.value">
        <template #empty>
          <Problem v-if="list.isError.value" :error="list.error.value" @retry="list.refetch()" />
          <Notice v-else :icon="ListChecks" :title="t('availability.empty')" :description="t('availability.emptyNote')" class="border-0 bg-transparent p-4 shadow-none md:p-4" />
        </template>
      </DataTable>
    </Panel>

    <Confirm
      :open="pending !== null"
      :title="pending ? t('availability.confirm', { target: target(pending.rule), tier: t(`tier.${pending.tier}`) }) : ''"
      :description="pending ? t(`availability.impact.${pending.tier}`, { principal: principal(pending.rule) }) : ''"
      :action="t('ui.confirm')"
      :busy="save.isPending"
      @update:open="pending = null"
      @confirm="pending && put(pending.rule, pending.tier)"
    />
  </Page>
</template>
