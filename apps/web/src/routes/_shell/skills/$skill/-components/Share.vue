<script setup lang="ts">
import { Copy } from '@lucide/vue'
import { Picker } from '@skillroute/components'
import { useCopy, useOptions } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Button, Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle, Separator, Spinner } from '@skillroute/shadcn'
import { computed, reactive, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { useDirectory, useMe } from '../../../../../composables'
import { absolute } from '../../../../../utils'
import Grants from './Grants.vue'
import { presets } from './grants'
import { useSkill } from './skill'
import Visibility from './Visibility.vue'

const props = defineProps<{ skill: string }>()

const open = defineModel<boolean>('open', { required: true })

const { t } = useI18n()
const copy = useCopy()
const { tenant, held } = useMe()
const { members, groups } = useDirectory()
const { path, can } = useSkill(() => props.skill)

const settings = ingest.useListSettings(() => String(tenant.value?.id ?? ''), { query: { enabled: () => open.value && Boolean(tenant.value) } })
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

const permitted = (slug: string) => (registry.data.value?.roles.find((item) => item.slug === slug)?.permissions ?? []).every((permission) => can(permission) || held(permission))
const principal = ref('')
const role = ref<string>('skills-reader')
const term = ref('never')
const outside = computed(() => principal.value.startsWith('node:'))
const roles = useOptions('role', presets)
const choices = computed(() => roles.value.map((item) => ({ ...item, disabled: (outside.value && item.value !== 'skills-reader') || !permitted(item.value), detail: !permitted(item.value) ? t('share.beyond') : undefined })))
const terms = computed(() => ['never', '7', '30', '90'].map((value) => ({ value, label: value === 'never' ? t('share.forever') : t('share.days', { n: Number(value) }) })))

watch(open, (value) => {
  if (!value) return
  principal.value = ''
  role.value = 'skills-reader'
  term.value = 'never'
})
watch(outside, (value) => value && (role.value = 'skills-reader'))

const create = reactive(ingest.useCreateBinding({ mutation: { meta: { invalidates: [['bindings']] } } }))
const drop = reactive(ingest.useDeleteBinding({ mutation: { meta: { invalidates: [['bindings']] } } }))

function add() {
  const [type = '', id = ''] = principal.value.split(':')
  const expires = term.value === 'never' ? undefined : new Date(Date.now() + Number(term.value) * 86_400_000).toISOString()
  create.mutate({ data: { principal_type: type as 'member' | 'group' | 'node', principal_id: id, role_type: 'preset', role_id: role.value, scope_type: 'skill', scope_id: path.value, expires_at: expires } }, {
    onSuccess: (binding) => {
      principal.value = ''
      toast.success(t('share.added', { role: t(`role.${binding.role_id}`) }), { action: { label: t('ui.undo'), onClick: () => drop.mutate({ binding: binding.id }) } })
    },
  })
}
</script>

<template>
  <Dialog v-model:open="open">
    <DialogContent class="sm:max-w-2xl">
      <DialogHeader>
        <DialogTitle>{{ t('share.title', { uri: path }) }}</DialogTitle>
        <DialogDescription>{{ t('share.description') }}</DialogDescription>
      </DialogHeader>
      <div class="flex flex-wrap items-center gap-2">
        <Picker v-model="principal" :options="principals" :label="t('share.principal')" class="min-w-56 flex-1" />
        <Picker v-model="role" :options="choices" :label="t('share.role')" class="w-32" />
        <Picker v-model="term" :options="terms" :label="t('share.term')" class="w-28" />
        <Button size="sm" :disabled="!principal || create.isPending" @click="add">
          <Spinner v-if="create.isPending" />
          {{ t('share.add') }}
        </Button>
      </div>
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
      <DialogFooter class="sm:justify-between">
        <Button variant="outline" size="sm" @click="copy(absolute(path))">
          <Copy />
          {{ t('skill.menu.copy') }}
        </Button>
        <Button size="sm" @click="open = false">
          {{ t('share.done') }}
        </Button>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
