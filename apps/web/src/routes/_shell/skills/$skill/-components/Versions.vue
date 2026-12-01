<script setup lang="ts">
import type { Version } from '@skillroute/models'
import { columnHelper, DataTable, Panel, Person, Tag } from '@skillroute/components'
import { useAgo } from '@skillroute/composables'
import { Link } from '@tanstack/vue-router'
import { h } from 'vue'
import { useI18n } from 'vue-i18n'
import { states, versionOf } from '../../../../../display'
import { now } from '../../../../../samples'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t } = useI18n()
const ago = useAgo(() => now)
const { path, versions, pointers } = useSkill(() => props.skill)

const column = columnHelper<Version>()
const columns = column.columns([
  column.accessor('label', {
    header: () => t('term.version'),
    cell: ({ row }) =>
      h(
        Link,
        { to: '/skills/$skill/versions/$version', params: { skill: path.value, version: versionOf(row.original) }, class: 'font-mono font-medium hover:underline', title: row.original.id },
        () => versionOf(row.original),
      ),
  }),
  column.accessor('state', { header: () => t('term.status'), cell: ({ getValue }) => h(Tag, { tone: states[getValue()], dot: true }, () => t(`state.${getValue()}`)) }),
  column.accessor('source', {
    header: () => t('term.source'),
    cell: ({ getValue }) => (getValue().kind === 'git' ? `${getValue().location.repo}@${getValue().location.ref} · ${getValue().revision}` : t('version.zip')),
    meta: { muted: true, mono: true },
  }),
  column.accessor('created_by', { header: () => t('term.author'), cell: ({ getValue }) => h(Person, { name: getValue() }) }),
  column.accessor('created_at', { header: () => t('term.created'), cell: ({ getValue }) => ago(getValue()), meta: { muted: true } }),
  column.display({
    id: 'channels',
    header: () => t('term.channels'),
    cell: ({ row }) =>
      h(
        'span',
        { class: 'flex gap-1' },
        pointers.value.filter((pointer) => pointer.version === row.original.id).map((pointer) => h(Tag, { tone: 'blue' }, () => pointer.name)),
      ),
  }),
])
</script>

<template>
  <Panel :title="t('skill.tabs.versions')" flush>
    <template #actions>
      <span class="text-xs text-muted-foreground">{{ t('skill.hidden') }}</span>
    </template>
    <DataTable :columns="columns" :data="versions" />
  </Panel>
</template>
