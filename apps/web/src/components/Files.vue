<script setup lang="ts">
import type * as models from '@skillroute/models'
import { CircleAlert, Code, Copy, Download, Eye, File, FileCode, FileText, Pencil, Save, Undo2 } from '@lucide/vue'
import { Editor, Enum, language, Notice, Picker, Titlebar, Viewer } from '@skillroute/components'
import { useCopy, useLabel, useOptions, useSize } from '@skillroute/composables'
import { ingest, reason, router, violations } from '@skillroute/queries'
import { Alert, AlertDescription, AlertTitle, Badge, Button, Field, FieldDescription, FieldLabel, Sheet, SheetContent, Skeleton } from '@skillroute/shadcn'
import { useQuery } from '@tanstack/vue-query'
import { useBlocker } from '@tanstack/vue-router'
import { useObjectUrl } from '@vueuse/core'
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { affected, basename, channels, digest, download, label, param } from '../utils'
import Confirm from './Confirm.vue'
import Modal from './Modal.vue'
import Problem from './Problem.vue'

type Failure = { error?: string; findings: models.ingest.Finding[] }

const props = withDefaults(defineProps<{ skill: string; version: string; files: models.ingest.File[]; editable?: boolean }>(), { editable: false })

const emit = defineEmits<{ saved: [version: string] }>()

const file = defineModel<string>('file', { required: true })

const { t } = useI18n()
const copy = useCopy()
const size = useSize()
const display = useLabel()
const choices = useOptions('channel', channels)

const decoder = new TextDecoder('utf-8', { fatal: true, ignoreBOM: true })
const media = ['image', 'audio', 'video'] as const

function decode(buffer: ArrayBuffer) {
  try {
    const text = decoder.decode(buffer)
    return text.includes('\u0000') ? undefined : text
  }
  catch {
    return undefined
  }
}

async function parse(path: string, blob: Blob) {
  const type = blob.type.toLowerCase().split(';', 1)[0]?.trim() ?? ''
  const preview = language(path) === 'markdown' ? 'markdown' : type === 'application/pdf' ? 'pdf' : media.find((kind) => type.startsWith(`${kind}/`))
  return { path, blob, type, preview, text: decode(await blob.arrayBuffer()) }
}

const current = computed(() => props.files.find((item) => item.path === file.value))
const content = useQuery({
  queryKey: ['router', 'files', () => props.skill, () => props.version, file],
  enabled: () => Boolean(current.value),
  staleTime: Infinity,
  queryFn: async ({ signal }) => {
    const path = file.value
    return parse(path, await router.readFile(encodeURIComponent(`${props.skill}/${path}`), { version: props.version }, { headers: { Accept: '*/*' }, signal }))
  },
})
const loaded = computed(() => content.data.value)

const drafts = reactive(new Map<string, string>())
const editing = ref(false)
const mode = ref<'preview' | 'source'>('preview')

const text = computed(() => (loaded.value?.text === undefined ? undefined : (drafts.get(loaded.value.path) ?? loaded.value.text)))
const view = computed(() => {
  const found = loaded.value
  if (found?.preview && (mode.value === 'preview' || found.text === undefined)) return found.preview
  return found?.text === undefined ? 'binary' : 'source'
})
const blob = computed(() => {
  const found = loaded.value
  if (!found) return undefined
  const draft = drafts.get(found.path)
  if (draft !== undefined) return new Blob([draft], { type: found.type })
  return found.preview === 'pdf' ? new Blob([found.blob], { type: 'application/pdf' }) : found.blob
})
const url = useObjectUrl(() => (['image', 'audio', 'video', 'pdf'].includes(view.value) ? blob.value : undefined))

const icon = (path: string) => (language(path) === 'markdown' ? FileText : language(path) ? FileCode : File)

function open(path: string) {
  if (props.files.some((item) => item.path === path)) file.value = path
}

function change(value: string) {
  const found = loaded.value
  if (found?.text === undefined) return
  if (value === found.text) drafts.delete(found.path)
  else drafts.set(found.path, value)
}

function edit() {
  editing.value = true
  mode.value = 'source'
}

watch(current, (value) => !value && (editing.value = false))

const discarding = ref(false)
const blocker = useBlocker({
  shouldBlockFn: ({ current: from, next }) => drafts.size > 0 && (next.pathname !== from.pathname || !(next.search as { file?: string }).file),
  enableBeforeUnload: () => drafts.size > 0,
  withResolver: true,
})

function keep() {
  discarding.value = false
  blocker.value.reset?.()
}

function discard() {
  drafts.clear()
  editing.value = false
  discarding.value = false
  blocker.value.proceed?.()
}

const saving = ref(false)
const channel = ref('stable')
const failure = ref<Failure>()
const create = reactive(ingest.useCreateVersion({ mutation: { meta: { invalidates: affected } } }))

function start() {
  if (!editing.value || !drafts.size) return
  failure.value = undefined
  saving.value = true
}

function submit() {
  failure.value = undefined
  const changes = [...drafts].map(([path, value]) => ({ path, text: value }))
  create.mutate({ skill: param(props.skill), data: { version: props.version, channel: channel.value, files: changes } }, {
    onSuccess: ({ results: [result] }) => {
      if (!result?.version || result.error) {
        failure.value = { error: result?.error, findings: result?.findings ?? [] }
        return
      }
      drafts.clear()
      editing.value = false
      saving.value = false
      const name = label({ id: result.version, label: result.label })
      if (result.created) toast.success(t('version.saved', { version: name }))
      else toast.info(t('version.unchanged', { version: name }))
      emit('saved', result.version)
    },
    onError: (error) => {
      const fields = Object.entries(violations(error))
      if (fields.length) failure.value = { error: reason(error), findings: fields.map(([field, message]) => ({ field, message, severity: 'error' })) }
    },
  })
}
</script>

<template>
  <Sheet :open="Boolean(current)" @update:open="(value) => !value && (file = '')">
    <SheetContent class="w-full gap-0 sm:max-w-5xl" :show-close-button="false">
      <Titlebar>
        <template #title>
          <span class="truncate font-mono text-sm">{{ current?.path }}</span>
          <Badge v-if="current && drafts.has(current.path)" variant="orange">
            {{ t('version.edited') }}
          </Badge>
        </template>
        <template #description>
          <span class="font-mono" :title="current?.digest">{{ current ? `${size(current.size)} · ${digest(current.digest)}` : '' }}</span>
        </template>
        <template #actions>
          <Button
            v-if="loaded?.preview && loaded.text !== undefined"
            variant="ghost"
            size="icon-sm"
            class="text-muted-foreground"
            :aria-label="t(mode === 'preview' ? 'ui.source' : 'ui.preview')"
            :title="t(mode === 'preview' ? 'ui.source' : 'ui.preview')"
            @click="mode = mode === 'preview' ? 'source' : 'preview'"
          >
            <Code v-if="mode === 'preview'" />
            <Eye v-else />
          </Button>
          <Button v-if="text !== undefined" variant="ghost" size="icon-sm" class="text-muted-foreground" :aria-label="t('ui.copy')" :title="t('ui.copy')" @click="copy(text)">
            <Copy />
          </Button>
          <Button v-if="loaded" variant="ghost" size="icon-sm" class="text-muted-foreground" :aria-label="t('ui.download')" :title="t('ui.download')" @click="download(blob, basename(loaded.path))">
            <Download />
          </Button>
          <template v-if="editable">
            <Button v-if="!editing" variant="ghost" size="icon-sm" class="text-muted-foreground" :disabled="loaded?.text === undefined" :aria-label="t('ui.edit')" :title="t('ui.edit')" @click="edit">
              <Pencil />
            </Button>
            <template v-else>
              <Button variant="ghost" size="icon-sm" class="text-muted-foreground" :disabled="!drafts.size" :aria-label="t('version.discard')" :title="t('version.discard')" @click="discarding = true">
                <Undo2 />
              </Button>
              <Button size="sm" class="mx-1" :disabled="!drafts.size" @click="start">
                <Save />
                {{ t('version.saveAs') }}
              </Button>
            </template>
          </template>
        </template>
      </Titlebar>
      <div class="flex min-h-0 flex-1">
        <nav class="hidden w-60 shrink-0 flex-col gap-0.5 overflow-y-auto border-r p-2 md:flex" :aria-label="t('term.file')">
          <Button
            v-for="item in files"
            :key="item.path"
            variant="ghost"
            size="sm"
            class="justify-start font-mono text-xs font-normal"
            :class="item.path === file && 'bg-accent text-accent-foreground'"
            :aria-current="item.path === file ? 'page' : undefined"
            @click="file = item.path"
          >
            <component :is="icon(item.path)" class="text-muted-foreground" />
            <span class="truncate">{{ item.path }}</span>
            <span v-if="drafts.has(item.path)" class="ml-auto size-1.5 shrink-0 rounded-full bg-primary" :title="t('version.edited')" />
          </Button>
        </nav>
        <div class="flex min-h-0 min-w-0 flex-1 flex-col">
          <div v-if="content.isError.value" class="p-5">
            <Problem :error="content.error.value" @retry="content.refetch()" />
          </div>
          <div v-else-if="!loaded" class="p-5">
            <Skeleton class="h-64 w-full" />
          </div>
          <Editor v-else-if="view === 'source'" :path="loaded.path" :model-value="text ?? ''" :readonly="!editing" class="flex-1" @update:model-value="change" @save="start" />
          <iframe v-else-if="view === 'pdf'" :src="url" :title="loaded.path" class="min-h-0 flex-1 border-0" />
          <div v-else class="min-h-0 flex-1 overflow-y-auto px-6 py-5">
            <Viewer v-if="view === 'markdown'" :path="loaded.path" :source="text ?? ''" @open="open" />
            <img v-else-if="view === 'image'" :src="url" :alt="loaded.path" class="mx-auto max-w-full rounded-md border">
            <audio v-else-if="view === 'audio'" :src="url" controls class="w-full" />
            <video v-else-if="view === 'video'" :src="url" controls class="mx-auto max-w-full rounded-md" />
            <Notice v-else :icon="File" :description="t('version.unreadable')">
              <Button variant="outline" size="sm" @click="download(blob, basename(loaded.path))">
                <Download />
                {{ t('ui.download') }}
              </Button>
            </Notice>
          </div>
        </div>
      </div>
    </SheetContent>
  </Sheet>

  <Modal v-model:open="saving" :title="t('version.saveAs')" :description="t('version.saveNote', { n: drafts.size }, drafts.size)" :action="t('version.saveAs')" :busy="create.isPending" @submit="submit">
    <Field>
      <FieldLabel for="channel">
        {{ t('term.channel') }}
      </FieldLabel>
      <Picker id="channel" v-model="channel" :options="choices" :label="t('term.channel')" class="w-full" />
      <FieldDescription>{{ t('version.channel') }}</FieldDescription>
    </Field>
    <Field>
      <FieldLabel>{{ t('version.changed') }}</FieldLabel>
      <div class="flex max-h-40 flex-col gap-1 overflow-y-auto rounded-md border bg-muted/40 px-3 py-2 font-mono text-xs">
        <span v-for="[path] in drafts" :key="path" class="truncate">{{ path }}</span>
      </div>
    </Field>
    <Alert v-if="failure" variant="destructive">
      <CircleAlert />
      <AlertTitle>{{ failure.error || t('version.failed') }}</AlertTitle>
      <AlertDescription v-if="failure.findings.length" class="flex flex-col gap-1">
        <span v-for="item in failure.findings" :key="`${item.field}:${item.message}`" class="flex items-start gap-2">
          <Enum kind="severity" :value="item.severity" />
          <span class="font-mono text-xs">{{ display('finding', item.field) }}</span>
          <span class="min-w-0">{{ item.message }}</span>
        </span>
      </AlertDescription>
    </Alert>
  </Modal>

  <Confirm
    :open="discarding || blocker.status === 'blocked'"
    :title="t('version.discardTitle', { n: drafts.size }, drafts.size)"
    :description="t('version.discardNote')"
    :action="t('version.discard')"
    @update:open="(value) => !value && keep()"
    @confirm="discard"
  />
</template>
