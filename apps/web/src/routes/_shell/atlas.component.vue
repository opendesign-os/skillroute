<script setup lang="ts">
import type { Branch, Dot, Group, Line } from '../../utils'
import { ArrowUpRight, Search, Shapes } from '@lucide/vue'
import { columnHelper, Enum, Heatmap, Page, Panel, Picker, useDataTable } from '@skillroute/components'
import { useLabel, useOptions } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { Badge, Button, InputGroup, InputGroupAddon, InputGroupInput, Label, Skeleton, Switch, ToggleGroup, ToggleGroupItem } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Branches, Network, Stage } from '../../components'
import { useCatalog, useSearchParams } from '../../composables'
import { hues, other, ranking, relations, short, swatches } from '../../utils'

type Listing = models.ingest.Listing

const { search, update } = useSearchParams('/_shell/atlas')
const keyword = computed({ get: () => search.value.q, set: (q: string) => update({ q }) })

const { t, n } = useI18n()
const display = useLabel()

const catalog = useCatalog()
const { pairs, find } = catalog
const skills = computed(() => catalog.skills.data.value ?? [])
const heat = (skill: Listing) => catalog.usage(skill.uri).recommended

const views = useOptions('atlas.views', models.View.options)
const facets = useOptions('atlas.facets', models.Facet.options)
const heats = useOptions('atlas.heats', models.Heat.options)

const domain = (skill: Listing) => (skill.domain && skill.domain !== 'other' ? skill.domain : other)
const named = (key: string, facet = search.value.facet) => (key === other ? t('atlas.other') : facet === 'domain' ? display('domain', key) : key)
const tally = (key: string) => skills.value.filter((skill) => domain(skill) === key).length
const domains = computed(() => [...new Set(skills.value.map(domain))].sort((a, b) => tally(b) - tally(a) || a.localeCompare(b)))
const leaders = computed(() => ranking(skills.value).slice(0, 12).map(([tag]) => tag))

const group = (skill: Listing) => (search.value.facet === 'domain' ? domain(skill) : (skill.tags.find((tag) => leaders.value.includes(tag)) ?? other))

const all = computed(() => relations(pairs.value, new Set(skills.value.map((skill) => short(skill.uri)))))
const enabled = computed(() => all.value.filter((line) => search.value.relations.includes(line.kind)))
const degree = computed(() => {
  const map = new Map<string, number>()
  for (const line of enabled.value) {
    map.set(line.source, (map.get(line.source) ?? 0) + 1)
    map.set(line.target, (map.get(line.target) ?? 0) + 1)
  }
  return map
})
const rivalry = computed(() => new Set(all.value.filter((line) => line.kind === 'rivals').flatMap((line) => [line.source, line.target])))

interface Row {
  skill: Listing
  group: string
  orphan: boolean
  rival: boolean
}

const data = computed<Row[]>(() =>
  skills.value.map((skill) => ({ skill, group: group(skill), orphan: !degree.value.get(short(skill.uri)), rival: rivalry.value.has(short(skill.uri)) })),
)
const column = columnHelper<Row>()
const columnFilters = computed<Array<{ id: string; value: unknown }>>({
  get: () => [
    ...(search.value.hidden.length ? [{ id: 'group', value: search.value.hidden }] : []),
    ...(search.value.orphans ? [{ id: 'orphan', value: true }] : []),
    ...(search.value.rivals ? [{ id: 'rival', value: true }] : []),
  ],
  set: (filters) => {
    const find = (id: string) => filters.find((filter) => filter.id === id)?.value
    update({ hidden: (find('group') as string[] | undefined) ?? [], orphans: find('orphan') === true, rivals: find('rival') === true })
  },
})
const table = useDataTable({
  columns: column.columns([
    column.accessor('group', { filterFn: (row, id, hidden: string[]) => !hidden.includes(row.getValue<string>(id)) }),
    column.accessor('orphan', { filterFn: 'equals' }),
    column.accessor('rival', { filterFn: 'equals' }),
  ]),
  data,
  columnFilters,
})
const count = (id: string, value: unknown) => table.getColumn(id)?.getFacetedUniqueValues().get(value) ?? 0
const orphans = computed(() => count('orphan', true))
const rivals = computed(() => count('rival', true))

const keys = computed(() => (search.value.facet === 'domain' ? domains.value : [...leaders.value, other]))
const color = (key: string) => swatches[keys.value.findIndex((item) => item === key) % swatches.length] ?? swatches.at(-1)!
const groups = computed<Group[]>(() => keys.value.map((key) => ({ key, label: named(key), color: color(key), count: count('group', key) })).filter((item) => item.count))

const query = computed(() => search.value.q.trim().toLowerCase())
const matches = (skill: Listing) => !query.value || `${short(skill.uri)} ${skill.description} ${skill.domain} ${display('domain', skill.domain)} ${skill.tags.join(' ')}`.toLowerCase().includes(query.value)

const visible = computed(() => table.getFilteredRowModel().rows.map((row) => row.original.skill))

const dots = computed<Dot[]>(() =>
  visible.value.map((skill) => ({
    id: short(skill.uri),
    label: short(skill.uri).split('/').at(-1)!,
    group: group(skill),
    color: color(group(skill)),
    size: 3 + Math.sqrt(heat(skill)) * 0.42,
    heat: heat(skill),
    dim: !matches(skill),
  })),
)
const ids = computed(() => new Set(dots.value.map((dot) => dot.id)))
const lines = computed<Line[]>(() => enabled.value.filter((line) => ids.value.has(line.source) && ids.value.has(line.target)))
const legend = computed(() => models.Relation.options.filter((kind) => search.value.relations.includes(kind)).map((kind) => ({ label: t(`atlas.relations.${kind}`), color: hues[kind], dashed: kind === 'duplicates' || kind === 'rivals' })))
const found = computed(() => (query.value ? visible.value.filter(matches).length : 0))

function flip(key: string) {
  update({ hidden: search.value.hidden.includes(key) ? search.value.hidden.filter((item) => item !== key) : [...search.value.hidden, key] })
}
function solo(key: string) {
  update({ hidden: groups.value.map((item) => item.key).filter((item) => item !== key) })
}
function toggle(kind: models.Relation) {
  update({ relations: search.value.relations.includes(kind) ? search.value.relations.filter((item) => item !== kind) : [...search.value.relations, kind] })
}

const cell = ref<{ row: string; column: string } | null>(null)
const rows = computed(() => domains.value.map((key) => ({ key, label: named(key, 'domain') })))
const columns = computed(() => leaders.value.map((tag) => ({ key: tag, label: tag })))
const value = (key: string, tag: string) =>
  skills.value.filter((skill) => domain(skill) === key && skill.tags.includes(tag)).reduce((sum, skill) => sum + (search.value.heat === 'routed' ? heat(skill) : 1), 0)
const format = (amount: number) => (search.value.heat === 'routed' ? n(amount, 'compact') : n(amount, 'integer'))
const members = computed(() => (cell.value ? skills.value.filter((skill) => domain(skill) === cell.value!.row && skill.tags.includes(cell.value!.column)).sort((a, b) => heat(b) - heat(a)) : []))

function pick(id: string) {
  cell.value = null
  update({ focus: id })
}
function choose(row: string, column: string) {
  cell.value = { row, column }
  update({ focus: '' })
}

const focus = computed(() => (search.value.focus ? find(search.value.focus) : undefined))
const path = computed(() => (focus.value ? short(focus.value.uri) : ''))
const usage = computed(() => (focus.value ? catalog.usage(focus.value.uri) : undefined))
const outgoing = computed(() => all.value.filter((line) => line.source === path.value))
const incoming = computed(() => all.value.filter((line) => line.target === path.value))
const hottest = computed(() => [...skills.value].sort((a, b) => heat(b) - heat(a)).slice(0, 8))

const rooted = computed(() => focus.value ?? hottest.value[0])
const tree = computed(() => {
  const skill = rooted.value
  if (!skill) return undefined
  const id = short(skill.uri)
  const leaf = (other: string) => {
    const found = find(other)
    return { id: other, label: other, color: found ? color(group(found)) : swatches.at(-1)! }
  }
  const pick = (kind: Line['kind'], side: 'source' | 'target') => all.value.filter((line) => line.kind === kind && line[side] === id).map((line) => leaf(side === 'source' ? line.target : line.source))
  const pairs = (kind: Line['kind']) => all.value.filter((line) => line.kind === kind && (line.source === id || line.target === id)).map((line) => leaf(line.source === id ? line.target : line.source))
  const siblings = skills.value
    .filter((item) => domain(item) === domain(skill) && item.uri !== skill.uri)
    .sort((a, b) => heat(b) - heat(a))
    .slice(0, 6)
    .map((item) => leaf(short(item.uri)))
  const branches: Branch[] = [
    { key: 'requires', label: t('atlas.branches.requires'), color: hues.requires, items: pick('requires', 'source') },
    { key: 'required', label: t('atlas.branches.required'), color: hues.requires, items: pick('requires', 'target') },
    { key: 'successor', label: t('atlas.branches.successor'), color: hues.successor, items: pick('successor', 'source') },
    { key: 'predecessor', label: t('atlas.branches.predecessor'), color: hues.successor, items: pick('successor', 'target') },
    { key: 'duplicates', label: t('atlas.branches.duplicates'), color: hues.duplicates, items: pairs('duplicates') },
    { key: 'rivals', label: t('atlas.branches.rivals'), color: hues.rivals, items: pairs('rivals') },
    { key: 'siblings', label: t('atlas.branches.siblings', { domain: named(domain(skill), 'domain') }), color: color(group(skill)), items: siblings },
  ].filter((branch) => branch.items.length)
  return {
    root: { id, label: id, color: color(group(skill)), meta: t('atlas.rootMeta', { n: n(heat(skill), 'integer'), domain: named(domain(skill), 'domain') }) },
    branches,
  }
})
</script>

<template>
  <Page :title="t('atlas.title')" :description="t('atlas.description', { skills: n(skills.length, 'integer'), relations: n(all.length, 'integer') })">
    <template #actions>
      <InputGroup class="h-8 w-52 shadow-none">
        <InputGroupAddon>
          <Search />
        </InputGroupAddon>
        <InputGroupInput v-model="keyword" class="text-[13px]" :placeholder="t('atlas.search')" :aria-label="t('atlas.search')" />
      </InputGroup>
      <Picker v-if="search.view !== 'matrix'" :model-value="search.facet" :options="facets" :label="t('atlas.facet')" :icon="Shapes" @update:model-value="(facet) => facet && update({ facet, hidden: [] })" />
      <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="search.view" :aria-label="t('atlas.view')" @update:model-value="(value) => value && update({ view: value as models.View })">
        <ToggleGroupItem v-for="option in views" :key="option.value" :value="option.value">
          {{ option.label }}
        </ToggleGroupItem>
      </ToggleGroup>
    </template>

    <div class="grid flex-1 gap-4" :class="search.view === 'matrix' ? 'xl:grid-cols-[minmax(0,1fr)_19rem]' : 'xl:grid-cols-[14rem_minmax(0,1fr)_19rem]'">
      <aside v-if="search.view !== 'matrix'" class="relative -ml-2 min-w-0">
        <div class="flex flex-col gap-4 xl:absolute xl:inset-0">
          <h2 class="flex min-h-14 shrink-0 items-center pt-1 pr-3.5 pl-2 text-[15px] font-semibold tracking-tight">
            {{ t('atlas.filters') }}
          </h2>
          <section class="flex min-h-0 flex-col gap-1.5 xl:flex-1">
            <div class="flex h-6 shrink-0 items-center justify-between pr-3.5 pl-2">
              <h3 class="text-[11px] font-medium tracking-wider text-muted-foreground uppercase">
                {{ t(`atlas.facets.${search.facet}`) }}
              </h3>
              <button v-if="search.hidden.length" type="button" class="text-xs font-medium text-primary hover:underline" @click="update({ hidden: [] })">
                {{ t('atlas.showAll') }}
              </button>
            </div>
            <ul class="space-y-0.5 overflow-y-auto [scrollbar-gutter:stable] xl:min-h-0 xl:flex-1">
              <li v-for="group in groups" :key="group.key" class="group/facet flex items-center">
                <button
                  type="button"
                  class="flex min-w-0 flex-1 items-center gap-2.5 rounded-md px-2 py-1.5 text-left text-[13px] outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50 focus-visible:ring-inset"
                  :aria-pressed="!search.hidden.includes(group.key)"
                  @click="flip(group.key)"
                >
                  <span
                    class="size-3 shrink-0 rounded-[4px] border-2"
                    :style="search.hidden.includes(group.key) ? { borderColor: group.color } : { background: group.color, borderColor: group.color }"
                    aria-hidden="true"
                  />
                  <span class="min-w-0 flex-1 truncate" :class="search.hidden.includes(group.key) && 'text-muted-foreground line-through'">{{ group.label }}</span>
                  <span class="text-xs text-muted-foreground tabular-nums">{{ group.count }}</span>
                </button>
                <button type="button" class="ml-1 hidden rounded px-1.5 text-[11px] text-primary group-hover/facet:block hover:underline" @click="solo(group.key)">
                  {{ t('atlas.only') }}
                </button>
              </li>
            </ul>
          </section>
          <section class="shrink-0 space-y-1.5 pr-3.5 pl-2">
            <h3 class="text-[11px] font-medium tracking-wider text-muted-foreground uppercase">
              {{ t('atlas.relationTypes') }}
            </h3>
            <ul class="-mx-2 space-y-0.5">
              <li v-for="kind in models.Relation.options" :key="kind">
                <button
                  type="button"
                  class="flex w-full items-center gap-2.5 rounded-md px-2 py-1.5 text-left text-[13px] outline-none hover:bg-muted focus-visible:ring-3 focus-visible:ring-ring/50"
                  :aria-pressed="search.relations.includes(kind)"
                  @click="toggle(kind)"
                >
                  <span
                    class="size-3 shrink-0 rounded-full border-2"
                    :style="search.relations.includes(kind) ? { background: hues[kind], borderColor: hues[kind] } : { borderColor: hues[kind] }"
                    aria-hidden="true"
                  />
                  <span class="flex-1" :class="!search.relations.includes(kind) && 'text-muted-foreground line-through'">{{ t(`atlas.relations.${kind}`) }}</span>
                  <span class="text-xs text-muted-foreground tabular-nums">{{ all.filter((line) => line.kind === kind).length }}</span>
                </button>
              </li>
            </ul>
          </section>
          <section class="shrink-0 space-y-3 pr-3.5 pb-1 pl-2">
            <h3 class="text-[11px] font-medium tracking-wider text-muted-foreground uppercase">
              {{ t('atlas.focusOn') }}
            </h3>
            <div class="flex items-center gap-2.5">
              <Switch id="orphans" :model-value="search.orphans" @update:model-value="(orphans) => update({ orphans })" />
              <Label for="orphans" class="flex-1 text-[13px] font-normal">{{ t('atlas.orphans') }}</Label>
              <span class="text-xs text-muted-foreground tabular-nums">{{ orphans }}</span>
            </div>
            <div class="flex items-center gap-2.5">
              <Switch id="rivals" :model-value="search.rivals" @update:model-value="(rivals) => update({ rivals })" />
              <Label for="rivals" class="flex-1 text-[13px] font-normal">{{ t('atlas.rivalsOnly') }}</Label>
              <span class="text-xs text-muted-foreground tabular-nums">{{ rivals }}</span>
            </div>
          </section>
        </div>
      </aside>

      <Panel :title="t(`atlas.views.${search.view}`)" flush>
        <template #actions>
          <span v-if="search.view !== 'matrix' && query" class="text-xs text-muted-foreground">{{ t('atlas.found', { n: found }) }}</span>
          <span v-if="search.view === 'tree' && tree" class="text-xs text-muted-foreground">{{ t('atlas.treeRoot', { uri: tree.root.id }) }}</span>
          <span v-else-if="search.view !== 'matrix'" class="text-xs text-muted-foreground">{{ t('atlas.shown', { n: dots.length, lines: lines.length }) }}</span>
          <ToggleGroup v-else type="single" variant="segment" :spacing="1" :model-value="search.heat" :aria-label="t('atlas.heat')" @update:model-value="(value) => value && update({ heat: value as models.Heat })">
            <ToggleGroupItem v-for="option in heats" :key="option.value" :value="option.value">
              {{ option.label }}
            </ToggleGroupItem>
          </ToggleGroup>
        </template>
        <Transition mode="out-in" enter-active-class="animate-in fade-in zoom-in-95 duration-500" leave-active-class="animate-out fade-out duration-200">
          <Network
            v-if="search.view === 'clusters' || search.view === 'graph'"
            key="network"
            :dots="dots"
            :lines="lines"
            :groups="groups"
            :mode="search.view === 'graph' ? 'graph' : 'clusters'"
            :selected="search.focus"
            :core="t('atlas.core', { n: n(skills.length, 'integer') })"
            :legend="legend"
            @select="(id) => update({ focus: id })"
          />
          <Branches v-else-if="search.view === 'tree' && tree" key="tree" :root="tree.root" :branches="tree.branches" @select="(id) => update({ focus: id })" />
          <Stage v-else-if="search.view === 'tree' && catalog.skills.isPending.value" key="pending">
            <Skeleton class="absolute inset-5" />
          </Stage>
          <div v-else-if="search.view === 'matrix'" key="matrix" class="flex flex-1 flex-col">
            <p class="border-b px-5 py-2.5 text-xs text-muted-foreground">
              {{ t(`atlas.matrixNote.${search.heat}`) }}
            </p>
            <Stage>
              <div class="absolute inset-x-6 top-5 bottom-5">
                <Heatmap :rows="rows" :columns="columns" :value="value" :format="format" :measure="t(`atlas.heats.${search.heat}`)" :padding="5" :radius="7" :selected="cell ? `${cell.row}|${cell.column}` : ''" @select="choose" />
              </div>
            </Stage>
          </div>
        </Transition>
      </Panel>

      <aside class="relative -mx-2 min-w-0">
        <div class="flex flex-col gap-4 xl:absolute xl:inset-0">
          <header class="flex min-h-14 shrink-0 items-center justify-between gap-3 px-2 pt-1">
            <h2 class="truncate text-[15px] font-semibold tracking-tight">
              {{ focus ? path : cell ? `${cell.row} × ${cell.column}` : t('atlas.summary') }}
            </h2>
            <Button v-if="focus || cell" variant="ghost" size="xs" class="text-muted-foreground" @click="cell = null; update({ focus: '' })">
              {{ t('atlas.clear') }}
            </Button>
          </header>
          <div class="overflow-x-hidden px-2 pb-1 xl:min-h-0 xl:flex-1 xl:overflow-y-auto">
            <Transition mode="out-in" enter-active-class="animate-in fade-in slide-in-from-right-3 duration-300" leave-active-class="animate-out fade-out duration-150">
              <div v-if="focus && usage" :key="path" class="space-y-4">
                <p class="leading-relaxed text-foreground/80">
                  {{ focus.description }}
                </p>
                <div class="flex flex-wrap gap-1">
                  <Enum kind="visibility" :value="focus.visibility" />
                  <Enum kind="status" :value="focus.status" dot />
                  <Badge v-if="focus.domain" variant="blue">
                    {{ named(focus.domain, 'domain') }}
                  </Badge>
                  <Badge variant="gray" v-for="tag in focus.tags" :key="tag">
                    {{ tag }}
                  </Badge>
                </div>
                <dl class="grid grid-cols-2 gap-3">
                  <div class="rounded-lg bg-muted/60 p-3">
                    <dt class="text-xs text-muted-foreground">
                      {{ t('atlas.routed') }}
                    </dt>
                    <dd class="mt-1 text-lg font-semibold tabular-nums">
                      {{ n(usage.recommended, 'integer') }}
                    </dd>
                  </div>
                  <div class="rounded-lg bg-muted/60 p-3">
                    <dt class="text-xs text-muted-foreground">
                      {{ t('atlas.adoption') }}
                    </dt>
                    <dd class="mt-1 text-lg font-semibold tabular-nums">
                      {{ usage.recommended ? n(usage.adoption, 'percent') : '—' }}
                    </dd>
                  </div>
                </dl>
                <section v-for="side in [{ key: 'outgoing', items: outgoing, other: (line: Line) => line.target }, { key: 'incoming', items: incoming, other: (line: Line) => line.source }]" :key="side.key" class="space-y-1.5">
                  <h3 class="text-[11px] font-medium tracking-wider text-muted-foreground uppercase">
                    {{ t(`atlas.${side.key}`) }} · {{ side.items.length }}
                  </h3>
                  <ul v-if="side.items.length" class="-mx-2 space-y-0.5">
                    <li v-for="line in side.items" :key="`${line.kind}:${line.source}>${line.target}`">
                      <button type="button" class="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-[13px] hover:bg-muted" @click="pick(side.other(line))">
                        <span class="size-2 shrink-0 rounded-full" :style="{ background: line.color }" aria-hidden="true" />
                        <span class="shrink-0 text-xs text-muted-foreground">{{ t(`atlas.relations.${line.kind}`) }}</span>
                        <span class="min-w-0 truncate">{{ side.other(line) }}</span>
                      </button>
                    </li>
                  </ul>
                  <p v-else class="text-[13px] text-muted-foreground">
                    {{ t('ui.none') }}
                  </p>
                </section>
                <Button size="sm" class="w-full" as-child>
                  <Link to="/skills/$skill" :params="{ skill: path }">
                    {{ t('atlas.open') }}
                    <ArrowUpRight />
                  </Link>
                </Button>
              </div>
              <ul v-else-if="cell" :key="`${cell.row}|${cell.column}`" class="-mx-2 space-y-0.5">
                <li v-for="skill in members" :key="skill.uri">
                  <button type="button" class="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-[13px] hover:bg-muted" @click="pick(short(skill.uri))">
                    <span class="min-w-0 flex-1 truncate">{{ short(skill.uri) }}</span>
                    <span class="text-xs text-muted-foreground tabular-nums">{{ n(heat(skill), 'integer') }}</span>
                  </button>
                </li>
              </ul>
              <div v-else key="summary" class="space-y-4">
                <dl class="grid grid-cols-2 gap-3">
                  <div v-for="stat in [
                    { key: 'skills', value: skills.length },
                    { key: 'groups', value: groups.length },
                    { key: 'relations', value: all.length },
                    { key: 'orphans', value: orphans },
                  ]" :key="stat.key" class="rounded-lg bg-muted/60 p-3"
                  >
                    <dt class="text-xs text-muted-foreground">
                      {{ t(`atlas.stats.${stat.key}`) }}
                    </dt>
                    <dd class="mt-1 text-lg font-semibold tabular-nums">
                      {{ n(stat.value, 'integer') }}
                    </dd>
                  </div>
                </dl>
                <section class="space-y-1.5">
                  <h3 class="text-[11px] font-medium tracking-wider text-muted-foreground uppercase">
                    {{ t('atlas.hottest') }}
                  </h3>
                  <ol class="-mx-2 space-y-0.5">
                    <li v-for="(skill, index) in hottest" :key="skill.uri">
                      <button type="button" class="flex w-full items-center gap-2 rounded-md px-2 py-1.5 text-left text-[13px] hover:bg-muted" @click="pick(short(skill.uri))">
                        <span class="w-4 shrink-0 text-xs text-muted-foreground tabular-nums">{{ index + 1 }}</span>
                        <span class="min-w-0 flex-1 truncate">{{ short(skill.uri) }}</span>
                        <span class="text-xs text-muted-foreground tabular-nums">{{ n(heat(skill), 'integer') }}</span>
                      </button>
                    </li>
                  </ol>
                </section>
                <p class="text-xs leading-relaxed text-muted-foreground">
                  {{ t('atlas.tip') }}
                </p>
              </div>
            </Transition>
          </div>
        </div>
      </aside>
    </div>
  </Page>
</template>
