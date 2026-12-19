<script setup lang="ts">
import { Copy } from '@lucide/vue'
import { Picker, Titlebar } from '@skillroute/components'
import { day, useCopy, useOptions } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest, violations } from '@skillroute/queries'
import { Button, Dialog, DialogContent, DialogFooter, FieldError, Separator, Spinner } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { computed, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { z } from 'zod'
import { useDirectory, useMe } from '../../../../../composables'
import { absolute } from '../../../../../utils'
import Grants from './Grants.vue'
import { presets } from './grants'
import { useSkill } from './skill'
import Visibility from './Visibility.vue'

const Grant = models.ingest.CreateBindingBody.pick({ role_id: true }).extend({ principal: models.ingest.CreateBindingBody.shape.principal_id, term: z.string() })
type Grant = z.input<typeof Grant>

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const copy = useCopy()
const { tenant, held } = useMe()
const { members, groups } = useDirectory()
const { path, can } = useSkill(() => props.skill)

const settings = ingest.useListSettings(() => encodeURIComponent(tenant.value?.address ?? ''), { query: { enabled: () => open.value && Boolean(tenant.value) } })
const nodes = ingest.useListNodes(undefined, { query: { enabled: open } })
const registry = ingest.useGetRegistry({ query: { staleTime: Infinity, enabled: open } })
const external = computed(() => settings.data.value?.settings.find((item) => item.name === 'skills.sharing')?.value === 'external')

const principals = computed(() => [
  ...(members.data.value ?? []).filter((item) => item.status === 'active').map((item) => ({ value: `member:${item.id}`, label: item.account?.name || item.email, detail: item.email, group: t('principal.member') })),
  ...(groups.data.value?.groups ?? []).map((item) => ({ value: `group:${item.id}`, label: item.name, detail: item.slug, group: t('principal.group') })),
  ...(external.value
    ? (nodes.data.value?.nodes ?? [])
        .filter((item) => item.status === 'active' && item.address !== '*' && item.address !== tenant.value?.address && !item.address.startsWith(`${tenant.value?.address}/`))
        .map((item) => ({ value: `node:${item.id}`, label: item.address, detail: item.name, group: t('share.tenants') }))
    : []),
])

const create = reactive(ingest.useCreateBinding({ mutation: { meta: { invalidates: [['bindings']] } } }))
const drop = reactive(ingest.useDeleteBinding({ mutation: { meta: { invalidates: [['bindings']] } } }))

const renamed: Record<string, keyof Grant> = { principal_type: 'principal', principal_id: 'principal', expires_at: 'term' }
const blank = (): Grant => ({ principal: '', role_id: 'reader', term: 'never' })

const form = useForm({
  defaultValues: blank(),
  validators: { onSubmit: Grant },
  onSubmit: ({ value }) => {
    const [type = '', id = ''] = value.principal.split(':')
    const expires = value.term === 'never' ? undefined : new Date(Date.now() + Number(value.term) * day).toISOString()
    create.mutate({ data: { principal_type: type as 'member' | 'group' | 'node', principal_id: id, role_type: 'preset', role_id: value.role_id, scope_type: 'skill', scope_id: path.value, expires_at: expires } }, {
      onSuccess: (binding) => {
        form.setFieldValue('principal', '')
        toast.success(t('share.added', { role: t(`role.${binding.role_id}`) }), { action: { label: t('ui.undo'), onClick: () => drop.mutate({ binding: binding.id }) } })
      },
      onError: (error) => form.setErrorMap({ onSubmit: { fields: Object.fromEntries(Object.entries(violations(error)).map(([name, message]) => [renamed[name] ?? name, message])) } }),
    })
  },
})
const principal = form.useSelector((state) => state.values.principal)
const ready = form.useSelector((state) => state.canSubmit)

const permitted = (slug: string) => (registry.data.value?.roles.find((item) => item.slug === slug)?.permissions ?? []).every((permission) => can(permission) || held(permission))
const outside = computed(() => principal.value.startsWith('node:'))
const roles = useOptions('role', presets)
const choices = computed(() => roles.value.map((item) => ({ ...item, disabled: (outside.value && item.value !== 'reader') || !permitted(item.value), detail: !permitted(item.value) ? t('share.beyond') : undefined })))
const terms = computed(() => ['never', '7', '30', '90'].map((value) => ({ value, label: value === 'never' ? t('share.forever') : t('share.days', { n: Number(value) }) })))

watch(open, (value) => {
  if (!value) return
  form.reset(blank())
  create.reset()
})
watch(outside, (value) => value && form.setFieldValue('role_id', 'reader'))
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="gap-0 p-0 sm:max-w-2xl" :show-close-button="false">
      <Titlebar :title="t('share.title', { uri: path })" :description="t('share.description')">
        <template #actions>
          <Button variant="ghost" size="icon-sm" class="text-muted-foreground" :aria-label="t('skill.menu.copy')" :title="t('skill.menu.copy')" @click="copy(absolute(path))">
            <Copy />
          </Button>
        </template>
      </Titlebar>
      <div class="grid gap-4 p-5">
        <form class="grid gap-2" @submit.prevent="form.handleSubmit()">
          <div class="flex flex-wrap items-center gap-2">
            <form.Field v-slot="{ field }" name="principal">
              <Picker :model-value="field.state.value" :options="principals" :label="t('share.principal')" class="min-w-56 flex-1" :aria-invalid="field.state.meta.errors.length > 0 || undefined" @update:model-value="field.handleChange" />
            </form.Field>
            <form.Field v-slot="{ field }" name="role_id">
              <Picker :model-value="field.state.value" :options="choices" :label="t('share.role')" class="w-32" @update:model-value="field.handleChange" />
            </form.Field>
            <form.Field v-slot="{ field }" name="term">
              <Picker :model-value="field.state.value" :options="terms" :label="t('share.term')" class="w-28" @update:model-value="field.handleChange" />
            </form.Field>
            <Button type="submit" size="sm" :disabled="!principal || !ready || create.isPending">
              <Spinner v-if="create.isPending" />
              {{ t('share.add') }}
            </Button>
          </div>
          <form.Subscribe v-slot="errors" :selector="(state) => [...(state.fieldMeta.principal?.errors ?? []), ...(state.fieldMeta.role_id?.errors ?? []), ...(state.fieldMeta.term?.errors ?? [])]">
            <FieldError v-if="errors.length" :errors="errors" />
          </form.Subscribe>
        </form>
        <p v-if="!external" class="text-xs text-muted-foreground">
          {{ t('share.internal') }}
        </p>
        <section class="space-y-2">
          <h3 class="text-[13px] font-semibold">
            {{ t('share.access') }}
          </h3>
          <Grants :skill="path" editable />
        </section>
        <Separator />
        <section class="space-y-2">
          <h3 class="text-[13px] font-semibold">
            {{ t('skill.access.visibility') }}
          </h3>
          <Visibility :skill="path" />
        </section>
      </div>
      <DialogFooter class="border-t px-5 py-3">
        <Button size="sm" @click="open = false">
          {{ t('share.done') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
