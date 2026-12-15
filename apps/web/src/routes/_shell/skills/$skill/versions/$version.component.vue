<script setup lang="ts">
import type { File } from '@skillroute/models/ingest'
import type { ApiError } from '@skillroute/queries'
import { ArrowDownToLine, ArrowLeft, Check, Copy, Ellipsis, Eye, SearchX, ShieldX, Trash2, X } from '@lucide/vue'
import { columnHelper, DataTable, Enum, Menu, Notice, Page, Panel, useDataTable } from '@skillroute/components'
import { useAccess, useCopy, useTime } from '@skillroute/composables'
import { Decision } from '@skillroute/models/ingest'
import { reason, violations } from '@skillroute/queries'
import { useDeleteVersion, useGetSkill, useGetVersion, useReviewVersion, useWithdrawVersion } from '@skillroute/queries/ingest'
import { readFile } from '@skillroute/queries/router'
import { Badge } from '@skillroute/shadcn/components/badge'
import { Button } from '@skillroute/shadcn/components/button'
import { Field, FieldDescription, FieldError, FieldLabel } from '@skillroute/shadcn/components/field'
import { Textarea } from '@skillroute/shadcn/components/textarea'
import { useForm } from '@tanstack/vue-form'
import { useQuery } from '@tanstack/vue-query'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Confirm, Modal, Reviews, Uri } from '../../../../../components'
import { useEmpty, useViewer } from '../../../../../composables'
import { affected, digest, fields, param, short, versionOf } from '../../../../../utils'

const route = getRouteApi('/_shell/skills/$skill/versions/$version')
const params = route.useParams()
const navigate = route.useNavigate()

const { t, n } = useI18n()
const time = useTime()
const copy = useCopy()
const empty = useEmpty()
const { reviewer } = useViewer()

const path = computed(() => short(params.value.skill))
const key = computed(() => param(path.value))
const skill = useGetSkill(key)
const query = useGetVersion(key, () => params.value.version)
const detail = computed(() => query.data.value)
const missing = computed(() => (query.error.value as ApiError | null)?.status === 404)
const access = useAccess(() => skill.data.value?.role ?? 'none')
const decider = computed(() => {
  const state = detail.value?.state
  const found = skill.data.value
  if (!state || !found) return false
  if (found.visibility === 'public') return reviewer.value && (state === 'review' || (state === 'published' && !found.certified.includes(params.value.version)))
  return state === 'review' && access.can('admin')
})

const name = computed(() => (detail.value ? versionOf(detail.value) : ''))

const deciding = ref(false)
const review = reactive(useReviewVersion({
  mutation: {
    meta: {
      invalidates: affected,
      success: (_data: unknown, { data }: { data: Decision }) => ({ key: data.decision === 'approved' ? 'version.done.approve' : 'version.done.reject', params: { version: name.value } }),
    },
  },
}))

const form = useForm({
  defaultValues: { decision: 'approved', comment: '' } as Decision,
  validators: { onSubmit: Decision },
  onSubmit: ({ value }) => {
    const found = detail.value
    if (!found) return
    review.mutate(
      { skill: key.value, version: found.id, data: { decision: value.decision, comment: value.comment?.trim() || undefined } },
      { onSuccess: () => (deciding.value = false), onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }) },
    )
  },
})
const decision = form.useStore((state) => state.values.decision)

function start(value: Decision['decision']) {
  form.reset({ decision: value, comment: '' })
  review.reset()
  deciding.value = true
}

const confirming = ref<'yank' | 'revoke' | 'remove' | null>(null)
const withdraw = reactive(useWithdrawVersion({
  mutation: {
    meta: {
      invalidates: affected,
      success: (_data: unknown, { data }: { data: { state: string } }) => ({ key: data.state === 'yanked' ? 'version.done.yank' : 'version.done.revoke', params: { version: name.value } }),
    },
  },
}))
const remove = reactive(useDeleteVersion({ mutation: { meta: { invalidates: affected, success: () => ({ key: 'version.done.remove', params: { version: name.value } }) } } }))

function apply() {
  const kind = confirming.value
  const found = detail.value
  if (!kind || !found) return
  const target = { skill: key.value, version: found.id }
  if (kind === 'remove') {
    remove.mutate(target, {
      onSuccess: () => {
        confirming.value = null
        void navigate({ to: '/skills/$skill', params: { skill: path.value }, search: { tab: 'versions' } })
      },
    })
  }
  else {
    withdraw.mutate({ ...target, data: { state: kind === 'yank' ? 'yanked' : 'revoked' } }, { onSuccess: () => (confirming.value = null) })
  }
}

const menu = computed(() => {
  const state = detail.value?.state
  return [
    ...(access.can('write') && state === 'published' ? [{ label: t('version.yank'), icon: ArrowDownToLine, destructive: true, select: () => (confirming.value = 'yank') }] : []),
    ...(access.can('admin') && (state === 'published' || state === 'yanked') ? [{ label: t('version.revoke'), icon: ShieldX, destructive: true, select: () => (confirming.value = 'revoke') }] : []),
    ...(access.can('write') && (state === 'draft' || state === 'rejected') ? [{ label: t('version.remove'), icon: Trash2, destructive: true, select: () => (confirming.value = 'remove') }] : []),
    { label: t('version.copy'), icon: Copy, select: () => copy(detail.value?.id ?? '') },
  ]
})

const size = (bytes: number) => (bytes < 1024 ? `${n(bytes, 'integer')} B` : `${n(bytes / 1024, 'decimal')} KiB`)
const readable = /\.(md|ya?ml|py|sh|txt|json|toml)$/
const pinned = ['SKILL.md', 'scripts.yaml']
const rank = (path: string) => (pinned.includes(path) ? pinned.indexOf(path) : pinned.length)
const files = computed(() => [...(detail.value?.manifest ?? [])].sort((a, b) => rank(a.path) - rank(b.path) || a.path.localeCompare(b.path)))

const previewing = ref<File | null>(null)
const file = computed(() => (previewing.value ? encodeURIComponent(`${path.value}/${previewing.value.path}`) : ''))
const preview = useQuery({
  queryKey: ['router', 'files', file, 'text', () => params.value.version],
  enabled: () => Boolean(previewing.value),
  staleTime: Infinity,
  queryFn: async () => {
    const data: unknown = await readFile(file.value, { version: params.value.version })
    return data instanceof Blob ? data.text() : JSON.stringify(data, null, 2)
  },
})
const content = computed(() => {
  if (preview.isError.value) return t('ui.unavailable', { reason: reason(preview.error.value) })
  return preview.data.value ?? t('ui.loading')
})

const column = columnHelper<File>()
const columns = column.columns([
  column.accessor('path', { header: () => t('term.file'), meta: { class: 'font-mono text-xs' } }),
  column.accessor('size', { header: () => t('term.size'), cell: ({ getValue }) => size(getValue()), meta: { muted: true, align: 'end' } }),
  column.accessor('digest', { header: () => t('term.digest'), cell: ({ getValue }) => h('span', { title: getValue() }, digest(getValue())), meta: { muted: true, class: 'font-mono text-xs' } }),
  column.display({
    id: 'preview',
    cell: ({ row }) =>
      readable.test(row.original.path) ? h(Button, { variant: 'ghost', size: 'icon-xs', 'aria-label': t('version.preview'), onClick: () => (previewing.value = row.original) }, () => h(Eye)) : null,
  }),
])

const table = useDataTable({ columns, data: files })

const values = computed(() =>
  fields.map((field) => ({
    field,
    generated: field === 'requires' ? [] : ([] as string[]).concat(detail.value?.annotation?.[field] ?? []).filter(Boolean),
    effective: ([] as string[]).concat(detail.value?.effective[field] ?? []).filter(Boolean),
    conflict: detail.value?.conflicts.includes(field) ?? false,
  })),
)

const origin = computed(() => {
  const source = detail.value?.source
  if (source?.kind !== 'git') return [{ key: 'term.source', value: t('version.zip') }]
  return [
    { key: 'term.repo', value: source.location?.repo ?? '' },
    { key: 'term.branch', value: source.location?.ref ?? '' },
    { key: 'term.revision', value: source.revision ?? '' },
    { key: 'term.path', value: source.path || t('sources.root') },
    { key: 'term.channel', value: source.channel },
  ] as const
})
</script>

<template>
  <Page v-if="!detail" :title="`${path} · ${params.version}`">
    <p v-if="!missing" class="py-10 text-center text-muted-foreground">
      {{ empty(query) }}
    </p>
    <Notice v-else :icon="SearchX" :title="t('version.missing')" :description="t('skill.missingDetail')">
      <Button variant="outline" size="sm" as-child>
        <Link to="/skills/$skill" :params="{ skill: path }" :search="{ tab: 'versions' }">
          {{ t('version.back') }}
        </Link>
      </Button>
    </Notice>
  </Page>
  <Page v-else :title="`${path} · ${versionOf(detail)}`" :description="t('version.description', { id: digest(detail.id), author: detail.created_by, time: time(detail.created_at) })">
    <template #actions>
      <Enum kind="state" :value="detail.state" dot />
      <Enum v-for="name in detail.channels" :key="name" kind="channel" :value="name" />
      <Button variant="ghost" size="sm" class="font-normal" as-child>
        <Link to="/skills/$skill" :params="{ skill: path }" :search="{ tab: 'versions' }">
          <ArrowLeft />
          {{ t('version.back') }}
        </Link>
      </Button>
      <template v-if="decider">
        <Button variant="outline" size="sm" @click="start('rejected')">
          <X />
          {{ t('version.reject') }}
        </Button>
        <Button size="sm" @click="start('approved')">
          <Check />
          {{ t('version.approve') }}
        </Button>
      </template>
      <Menu :items="menu">
        <Button variant="outline" size="icon-sm" :aria-label="t('ui.more')">
          <Ellipsis />
        </Button>
      </Menu>
    </template>

    <div class="grid items-start gap-4 xl:grid-cols-[1.55fr_1fr]">
      <div class="flex min-w-0 flex-col gap-4">
        <Panel :title="t('version.reviews')">
          <Reviews :reviews="detail.reviews" />
        </Panel>
        <Panel :title="t('version.files')" :description="t('version.total', { n: detail.manifest.length, size: size(detail.manifest.reduce((sum, file) => sum + file.size, 0)) })" flush>
          <DataTable :table="table" />
        </Panel>
      </div>
      <div class="flex min-w-0 flex-col gap-4">
        <Panel :title="t('version.source')">
          <dl class="divide-y">
            <div v-for="row in origin" :key="row.key" class="flex items-center justify-between gap-4 py-2.5 first:pt-0 last:pb-0">
              <dt class="text-muted-foreground">
                {{ t(row.key) }}
              </dt>
              <dd class="truncate font-mono text-xs">
                {{ row.value }}
              </dd>
            </div>
          </dl>
        </Panel>
        <Panel :title="t('version.values')" :description="t('version.model', { model: detail.annotation?.model || '—' })">
          <dl class="divide-y">
            <div v-for="row in values" :key="row.field" class="space-y-2 py-3 first:pt-0 last:pb-0">
              <dt class="flex items-center gap-1.5 font-medium">
                {{ t(`field.${row.field}`) }}
                <Badge v-if="row.conflict" variant="orange">
                  {{ t('version.conflict') }}
                </Badge>
              </dt>
              <dd v-if="row.field === 'requires'" class="space-y-1.5">
                <div v-for="item in detail.annotation?.requires" :key="item.ref" class="flex items-center gap-2">
                  <Uri v-if="item.uri" :uri="item.uri" />
                  <span v-else class="text-muted-foreground">{{ item.ref }}</span>
                  <Enum kind="basis" :value="item.from" />
                </div>
                <p v-if="!detail.annotation?.requires.length" class="text-[13px] text-muted-foreground">
                  {{ t('ui.none') }}
                </p>
              </dd>
              <dd v-else-if="row.field === 'questions'" class="space-y-1 text-[13px]">
                <p v-for="value in row.effective" :key="value" class="truncate">
                  {{ value }}
                </p>
                <p v-if="!row.effective.length" class="text-muted-foreground">
                  {{ t('ui.none') }}
                </p>
              </dd>
              <dd v-else class="grid grid-cols-[4.5rem_1fr] gap-x-3 gap-y-1.5 text-[13px]">
                <span class="text-muted-foreground">{{ t('version.generated') }}</span>
                <span class="flex flex-wrap gap-1">
                  <Badge variant="gray" v-for="value in row.generated" :key="value">{{ value }}</Badge>
                  <span v-if="!row.generated.length" class="text-muted-foreground">{{ t('ui.none') }}</span>
                </span>
                <span class="text-muted-foreground">{{ t('version.effective') }}</span>
                <span class="flex flex-wrap gap-1">
                  <Badge v-for="value in row.effective" :key="value" variant="blue">{{ value }}</Badge>
                  <span v-if="!row.effective.length" class="text-muted-foreground">{{ t('ui.none') }}</span>
                </span>
              </dd>
            </div>
          </dl>
        </Panel>
      </div>
    </div>

    <Modal
      v-model:open="deciding"
      :title="t(decision === 'approved' ? 'version.approveTitle' : 'version.rejectTitle', { version: name })"
      :description="t(decision === 'approved' ? 'version.approveDetail' : 'version.rejectDetail')"
      :action="t(decision === 'approved' ? 'version.approve' : 'version.reject')"
      :busy="review.isPending"
      :destructive="decision === 'rejected'"
      @submit="form.handleSubmit()"
    >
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
    </Modal>

    <Modal :open="previewing !== null" :title="previewing?.path ?? ''" :description="previewing?.digest ?? ''" class="sm:max-w-2xl" @update:open="previewing = null">
      <pre class="max-h-96 overflow-auto rounded-lg border bg-muted/60 p-3 font-mono text-xs leading-relaxed whitespace-pre-wrap">{{ content }}</pre>
    </Modal>

    <Confirm
      :open="confirming !== null"
      :title="confirming ? t(`version.confirm.${confirming}`, { version: versionOf(detail) }) : ''"
      :description="confirming ? t(`version.confirm.${confirming}Detail`) : ''"
      :action="confirming ? t(`version.${confirming}`) : ''"
      :busy="withdraw.isPending || remove.isPending"
      @update:open="confirming = null"
      @confirm="apply"
    />
  </Page>
</template>
