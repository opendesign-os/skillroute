<script setup lang="ts">
import type { Tile } from '@skillroute/components'
import type * as models from '@skillroute/models'
import { Globe, ListChecks, Plus, Trash2, UsersRound } from '@lucide/vue'
import { Board, columnHelper, DataTable, Donut, Enum, Notice, Page, Panel, Picker, Strip, useDataTable } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Badge, Button, Item, ItemActions, ItemContent, ItemDescription, ItemGroup, ItemTitle } from '@skillroute/shadcn'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Confirm, Entity, Problem } from '../../components'
import { chosen, ordered, useMe, useRules } from '../../composables'
import { affected } from '../../utils'
import { Rule } from './-components'

type Tier = models.ingest.Rule['tier']

const { t, n } = useI18n()
const { principal, target } = useRules()
const { tenant, granted } = useMe()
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

const split = (list: models.ingest.Rule[]) =>
  tiers.value.map((tier) => {
    const count = list.filter((rule) => rule.tier === tier.value).length
    return { label: tier.label, value: count, detail: n(count, 'integer') }
  })
const kinds = [['skill', 'term.skill'], ['node', 'term.namespace']] as const
const metrics = computed<Tile[]>(() => {
  const grouped = rules.value.filter((rule) => rule.principal.startsWith('group:'))
  const origins = sources.value.map((item) => ({ source: item.source, count: item.groups.length + (item.tenant ? 1 : 0) }))
  return [
    {
      label: t('availability.metrics.rules'),
      icon: ListChecks,
      value: n(scoped.value.length, 'integer'),
      detail: t('availability.metrics.rulesNote'),
      parts: kinds.map(([kind, label]) => {
        const count = scoped.value.filter((rule) => rule.target.startsWith(`${kind}:`)).length
        return { label: t(label), value: count, detail: n(count, 'integer') }
      }),
    },
    { label: t('availability.metrics.groups'), icon: UsersRound, value: n(grouped.length, 'integer'), detail: t('availability.metrics.groupsNote'), parts: split(grouped) },
    {
      label: t('availability.metrics.sources'),
      icon: Globe,
      value: n(origins.reduce((sum, item) => sum + item.count, 0), 'integer'),
      detail: t('availability.metrics.whitelist', { state: t(sources.value[0]?.tenant?.tier === 'blocked' ? 'availability.metrics.on' : 'availability.metrics.off') }),
      parts: origins.map((item) => ({ label: t(`source.${item.source}`), value: item.count, detail: n(item.count, 'integer') })),
    },
  ]
})
const mix = computed(() => split(scoped.value))
const ruled = computed(() => scoped.value.length > 0)
const writable = computed(() => granted('skills.availability.write'))
const implied = (source: 'public' | 'shared', tier: Tier): models.ingest.Rule => ({ id: 0, principal: `node:${tenant.value?.id}`, target: `source:${source}`, tier })

const save = reactive(ingest.useSetAvailability({ mutation: { meta: { invalidates: affected } } }))
const drop = reactive(ingest.useDeleteAvailability({ mutation: { meta: { invalidates: affected } } }))

const pending = ref<{ rule: models.ingest.Rule; tier: Tier } | null>(null)
const adding = ref(false)

function put(rule: models.ingest.Rule, tier: Tier, undo = true) {
  save.mutate({ data: { principal: rule.principal, target: rule.target, tier } }, {
    onSuccess: (saved) => {
      pending.value = null
      if (!undo) return
      const revert = rule.id ? () => put(rule, rule.tier, false) : () => drop.mutate({ id: saved.id })
      toast.success(t('availability.changed', { target: target(rule), tier: t(`tier.${tier}`) }), { action: { label: t('ui.undo'), onClick: revert } })
    },
  })
}

function change(rule: models.ingest.Rule, tier: Tier) {
  if (tier === rule.tier) return
  if (tier === 'blocked' || tier === 'required') pending.value = { rule, tier }
  else put(rule, tier)
}

function remove(rule: models.ingest.Rule) {
  drop.mutate({ id: rule.id }, {
    onSuccess: () => toast.success(t('availability.removed', { target: target(rule) }), { action: { label: t('ui.undo'), onClick: () => put(rule, rule.tier, false) } }),
  })
}

const column = columnHelper<models.ingest.Rule>()
const columns = column.columns([
  column.accessor('principal', {
    header: () => t('availability.principal'),
    cell: ({ row }) => h(Entity, { name: principal(row.original), detail: row.original.principal.startsWith('group:') ? t('principal.group') : tenant.value?.address, class: 'max-w-64' }),
    enableSorting: false,
  }),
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
    <template v-if="writable" #actions>
      <Button size="sm" @click="adding = true">
        <Plus />
        {{ t('availability.add') }}
      </Button>
    </template>

    <Strip :items="metrics" />

    <Board class="xl:grid-cols-3">
      <Panel :class="ruled ? 'xl:col-span-2' : 'xl:col-span-3'" :title="t('availability.sources')" :description="t('availability.sourcesNote')">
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
              <template v-else-if="writable">
                <Picker :model-value="item.fallback" :options="tiers" :label="t('term.tier')" class="w-32" :disabled="save.isPending" @update:model-value="(tier) => change(implied(item.source, item.fallback), tier)" />
                <span class="text-xs text-muted-foreground">{{ t('availability.default') }}</span>
              </template>
              <template v-else>
                <Enum kind="tier" :value="item.fallback" />
                <span class="text-xs text-muted-foreground">{{ t('availability.default') }}</span>
              </template>
            </ItemActions>
          </Item>
        </ItemGroup>
      </Panel>

      <Panel v-if="ruled" :title="t('availability.mix.title')" :description="t('availability.mix.description')">
        <Donut :parts="mix" pie />
      </Panel>
    </Board>

    <Panel :title="t('availability.rules')" :description="t('availability.rulesNote')" flush>
      <template #badges>
        <Badge v-if="scoped.length" variant="count">{{ t('availability.count', { n: scoped.length }, scoped.length) }}</Badge>
      </template>
      <DataTable :table="table" :loading="list.isPending.value">
        <template #empty>
          <Problem v-if="list.isError.value" :error="list.error.value" @retry="list.refetch()" />
          <Notice v-else :icon="ListChecks" :title="t('availability.empty')" :description="t('availability.emptyNote')">
            <Button v-if="writable" size="sm" @click="adding = true">
              <Plus />
              {{ t('availability.add') }}
            </Button>
          </Notice>
        </template>
      </DataTable>
    </Panel>

    <Rule v-model:open="adding" :rules="rules" />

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
