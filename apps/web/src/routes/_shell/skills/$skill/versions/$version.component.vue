<script setup lang="ts">
import type { File } from '@skillroute/models'
import { ArrowDownToLine, ArrowLeft, Check, Copy, Ellipsis, Eye, SearchX, ShieldX, Trash2, X } from '@lucide/vue'
import { columnHelper, DataTable, Menu, Page, Panel, Tag } from '@skillroute/components'
import { useAccess, useAgo, useCopy } from '@skillroute/composables'
import { invalid } from '@skillroute/queries'
import { Button } from '@skillroute/shadcn/components/button'
import { Field, FieldDescription, FieldError, FieldLabel } from '@skillroute/shadcn/components/field'
import { Textarea } from '@skillroute/shadcn/components/textarea'
import { useMutation } from '@tanstack/vue-query'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { computed, h, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import Confirm from '../../../../../components/Confirm.vue'
import Modal from '../../../../../components/Modal.vue'
import Notice from '../../../../../components/Notice.vue'
import Reviews from '../../../../../components/Reviews.vue'
import Uri from '../../../../../components/Uri.vue'
import { bases, digest, short, states, versionOf } from '../../../../../display'
import { detailOf, detailOfVersion, find, now } from '../../../../../samples'
import { store } from '../../../../../store'
import { persona } from '../../../../../viewer'

const route = getRouteApi('/_shell/skills/$skill/versions/$version')
const params = route.useParams()
const navigate = route.useNavigate()

const { t, n } = useI18n()
const ago = useAgo(() => now)
const copy = useCopy()

const path = computed(() => short(params.value.skill))
const detail = computed(() => detailOfVersion(path.value, params.value.version))
const access = useAccess(() => detailOf(path.value)?.role ?? 'none')
const reviewer = computed(() => persona.value === 'reviewer' && find(path.value)?.visibility === 'public')
const visible = computed(() => !!detail.value && (access.can('write') || reviewer.value || detail.value.state === 'published' || detail.value.state === 'yanked'))
const decider = computed(() => detail.value?.state === 'review' && (access.can('admin') || reviewer.value))

const deciding = ref<'approved' | 'rejected' | null>(null)
const comment = ref('')
const review = reactive(useMutation({ mutationFn: store.versions.review }))

function start(decision: 'approved' | 'rejected') {
  comment.value = ''
  review.reset()
  deciding.value = decision
}

function decide() {
  const decision = deciding.value
  const found = detail.value
  if (!decision || !found) return
  review.mutate(
    { skill: path.value, version: found.id, decision, comment: comment.value.trim() || undefined },
    {
      onSuccess: () => {
        toast.success(t(decision === 'approved' ? 'version.done.approve' : 'version.done.reject', { version: versionOf(found) }))
        deciding.value = null
      },
    },
  )
}

const confirming = ref<'yank' | 'revoke' | 'remove' | null>(null)
const withdraw = reactive(useMutation({ mutationFn: store.versions.withdraw }))
const remove = reactive(useMutation({ mutationFn: store.versions.delete }))

function apply() {
  const kind = confirming.value
  const found = detail.value
  if (!kind || !found) return
  const input = { skill: path.value, version: found.id }
  const done = () => {
    toast.success(t(`version.done.${kind}`, { version: versionOf(found) }))
    confirming.value = null
  }
  if (kind === 'remove') {
    remove.mutate(input, {
      onSuccess: () => {
        done()
        void navigate({ to: '/skills/$skill', params: { skill: path.value }, search: { tab: 'versions' } })
      },
    })
  }
  else {
    withdraw.mutate({ ...input, state: kind === 'yank' ? 'yanked' : 'revoked' }, { onSuccess: done })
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
const content = computed(() => {
  const file = previewing.value
  if (!file || !detail.value) return ''
  if (file.path !== 'SKILL.md') return t('version.sample.other', { path: file.path })
  const lines = Object.entries(detail.value.frontmatter).flatMap(([key, value]) =>
    value && typeof value === 'object' ? [`${key}:`, ...Object.entries(value).map(([inner, item]) => `  ${inner}: ${String(item)}`)] : [`${key}: ${String(value)}`],
  )
  return ['---', ...lines, '---', '', `# ${t('version.sample.title')}`, '', t('version.sample.body')].join('\n')
})

const column = columnHelper<File>()
const columns = column.columns([
  column.accessor('path', { header: () => t('term.file'), meta: { mono: true } }),
  column.accessor('size', { header: () => t('term.size'), cell: ({ getValue }) => size(getValue()), meta: { muted: true, align: 'end' } }),
  column.accessor('digest', { header: () => t('term.digest'), cell: ({ getValue }) => h('span', { title: getValue() }, digest(getValue())), meta: { muted: true, mono: true } }),
  column.display({
    id: 'preview',
    cell: ({ row }) =>
      readable.test(row.original.path) ? h(Button, { variant: 'ghost', size: 'icon-xs', 'aria-label': t('version.preview'), onClick: () => (previewing.value = row.original) }, () => h(Eye)) : null,
  }),
])

const values = computed(() =>
  (['domain', 'tags', 'requires', 'questions'] as const).map((field) => ({
    field,
    generated: field === 'requires' ? [] : ([] as string[]).concat(detail.value?.annotation?.[field] ?? []),
    effective: ([] as string[]).concat(detail.value?.effective[field] ?? []),
    conflict: detail.value?.conflicts.includes(field) ?? false,
  })),
)

const origin = computed(() => {
  const source = detail.value?.source
  if (source?.kind !== 'git') return [{ key: 'term.source', value: t('version.zip') }]
  return [
    { key: 'term.repo', value: source.location.repo },
    { key: 'term.branch', value: source.location.ref },
    { key: 'term.revision', value: source.revision },
    { key: 'term.path', value: source.path || t('sources.root') },
    { key: 'term.channel', value: source.channel },
  ] as const
})
</script>

<template>
  <Page v-if="!detail || !visible" :title="`${path} · ${params.version}`">
    <Notice :icon="SearchX" :title="t('version.missing')" :detail="t('skill.missingDetail')">
      <Button variant="outline" size="sm" as-child>
        <Link to="/skills/$skill" :params="{ skill: path }" :search="{ tab: 'versions' }">
          {{ t('version.back') }}
        </Link>
      </Button>
    </Notice>
  </Page>
  <Page v-else :title="`${path} · ${versionOf(detail)}`" :description="t('version.description', { id: digest(detail.id), author: detail.created_by, time: ago(detail.created_at) })">
    <template #actions>
      <Tag :tone="states[detail.state]" dot>
        {{ t(`state.${detail.state}`) }}
      </Tag>
      <Tag v-for="name in detail.channels" :key="name" tone="blue">
        {{ name }}
      </Tag>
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
        <Panel :title="t('version.files')" flush>
          <template #actions>
            <span class="text-xs text-muted-foreground">{{ t('version.total', { n: detail.manifest.length, size: size(detail.manifest.reduce((sum, file) => sum + file.size, 0)) }) }}</span>
          </template>
          <DataTable :columns="columns" :data="files" />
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
        <Panel :title="t('version.values')">
          <template #actions>
            <span class="text-xs text-muted-foreground">{{ t('version.model', { model: detail.annotation?.model ?? '—' }) }}</span>
          </template>
          <dl class="divide-y">
            <div v-for="row in values" :key="row.field" class="space-y-2 py-3 first:pt-0 last:pb-0">
              <dt class="flex items-center gap-1.5 font-medium">
                {{ t(`field.${row.field}`) }}
                <Tag v-if="row.conflict" tone="orange">
                  {{ t('version.conflict') }}
                </Tag>
              </dt>
              <dd v-if="row.field === 'requires'" class="space-y-1.5">
                <div v-for="item in detail.annotation?.requires" :key="item.ref" class="flex items-center gap-2">
                  <Uri v-if="item.uri" :uri="item.uri" />
                  <span v-else class="text-muted-foreground">{{ item.ref }}</span>
                  <Tag :tone="bases[item.from]">
                    {{ t(`basis.${item.from}`) }}
                  </Tag>
                </div>
              </dd>
              <dd v-else-if="row.field === 'questions'" class="space-y-1 text-[13px]">
                <p v-for="value in row.effective" :key="value" class="truncate">
                  {{ value }}
                </p>
              </dd>
              <dd v-else class="grid grid-cols-[4.5rem_1fr] gap-x-3 gap-y-1.5 text-[13px]">
                <span class="text-muted-foreground">{{ t('version.generated') }}</span>
                <span class="flex flex-wrap gap-1">
                  <Tag v-for="value in row.generated" :key="value">{{ value }}</Tag>
                </span>
                <span class="text-muted-foreground">{{ t('version.effective') }}</span>
                <span class="flex flex-wrap gap-1">
                  <Tag v-for="value in row.effective" :key="value" tone="blue">{{ value }}</Tag>
                </span>
              </dd>
            </div>
          </dl>
        </Panel>
      </div>
    </div>

    <Modal
      :open="deciding !== null"
      :title="t(deciding === 'approved' ? 'version.approveTitle' : 'version.rejectTitle', { version: versionOf(detail) })"
      :description="t(deciding === 'approved' ? 'version.approveDetail' : 'version.rejectDetail')"
      :action="t(deciding === 'approved' ? 'version.approve' : 'version.reject')"
      :busy="review.isPending"
      :disabled="deciding === 'rejected' && !comment.trim()"
      :destructive="deciding === 'rejected'"
      @update:open="deciding = null"
      @submit="decide"
    >
      <Field>
        <FieldLabel for="comment">
          {{ t('reviews.comment') }}
        </FieldLabel>
        <Textarea id="comment" v-model="comment" rows="4" class="shadow-none" />
        <FieldError v-if="invalid(review.error)['body.comment']" :errors="[invalid(review.error)['body.comment']]" />
        <FieldDescription v-else>
          {{ t('reviews.commentHint') }}
        </FieldDescription>
      </Field>
    </Modal>

    <Modal :open="previewing !== null" :title="previewing?.path ?? ''" :description="previewing?.digest ?? ''" class="sm:max-w-2xl" @update:open="previewing = null">
      <pre class="max-h-96 overflow-auto rounded-lg border bg-muted/60 p-3 font-mono text-xs leading-relaxed whitespace-pre-wrap">{{ content }}</pre>
    </Modal>

    <Confirm
      :open="confirming !== null"
      :title="confirming ? t(`version.confirm.${confirming}`, { version: versionOf(detail) }) : ''"
      :detail="confirming ? t(`version.confirm.${confirming}Detail`) : ''"
      :action="confirming ? t(`version.${confirming}`) : ''"
      :busy="withdraw.isPending || remove.isPending"
      @update:open="confirming = null"
      @confirm="apply"
    />
  </Page>
</template>
