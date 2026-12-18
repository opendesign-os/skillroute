<script setup lang="ts">
import { useMutationObserver } from '@vueuse/core'
import * as monaco from 'monaco-editor'
import { onBeforeUnmount, onMounted, shallowRef, useTemplateRef, watch } from 'vue'

const props = withDefaults(defineProps<{ path: string; readonly?: boolean }>(), { readonly: true })

const emit = defineEmits<{ save: [] }>()

const model = defineModel<string>({ required: true })

monaco.typescript.typescriptDefaults.setDiagnosticsOptions({ noSemanticValidation: true })

const host = useTemplateRef<HTMLElement>('host')
const editor = shallowRef<monaco.editor.IStandaloneCodeEditor>()
const models = new Map<string, monaco.editor.ITextModel>()

const theme = () => (document.documentElement.classList.contains('dark') ? 'vs-dark' : 'vs')

function language(path: string) {
  const name = path.split('/').at(-1)?.toLowerCase() ?? ''
  const extension = name.includes('.') ? `.${name.split('.').at(-1)}` : ''
  const found = monaco.languages.getLanguages().find((item) => item.filenames?.some((file) => file.toLowerCase() === name) || (extension !== '' && item.extensions?.includes(extension)))
  return found?.id ?? 'plaintext'
}

const text = (target: monaco.editor.ITextModel) => target.getValue(monaco.editor.EndOfLinePreference.TextDefined, true)

function open(path: string) {
  const found = models.get(path) ?? monaco.editor.createModel(model.value, language(path))
  models.set(path, found)
  if (text(found) !== model.value) found.setValue(model.value)
  editor.value?.setModel(found)
}

onMounted(() => {
  editor.value = monaco.editor.create(host.value!, {
    model: null,
    readOnly: props.readonly,
    theme: theme(),
    automaticLayout: true,
    minimap: { enabled: false },
    scrollBeyondLastLine: false,
    wordWrap: 'on',
    fontSize: 13,
    padding: { top: 12, bottom: 12 },
  })
  open(props.path)
  editor.value.addCommand(monaco.KeyMod.CtrlCmd | monaco.KeyCode.KeyS, () => emit('save'))
  editor.value.onDidChangeModelContent((event) => {
    const current = editor.value?.getModel()
    if (event.isFlush || !current) return
    const value = text(current)
    if (value !== model.value) model.value = value
  })
})

useMutationObserver(() => document.documentElement, () => monaco.editor.setTheme(theme()), { attributes: true, attributeFilter: ['class'] })

watch(() => props.path, open)
watch(() => props.readonly, (readOnly) => editor.value?.updateOptions({ readOnly }))
watch(model, (value) => {
  const current = editor.value?.getModel()
  if (current && text(current) !== value) current.setValue(value)
})

onBeforeUnmount(() => {
  editor.value?.dispose()
  models.forEach((item) => item.dispose())
})
</script>

<template>
  <div ref="host" class="h-full min-h-0 w-full" />
</template>
