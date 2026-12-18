<script setup lang="ts">
import * as models from '@skillroute/models'
import { Check, ChevronsUpDown, Plus } from '@lucide/vue'
import { accent, Logo, wash } from '@skillroute/components'
import { ingest, violations } from '@skillroute/queries'
import { Avatar, AvatarFallback, Badge, DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuLabel, DropdownMenuSeparator, DropdownMenuTrigger, Field, FieldDescription, FieldError, FieldGroup, FieldLabel, Input, SidebarMenu, SidebarMenuButton, SidebarMenuItem, Skeleton, Spinner, useSidebar } from '@skillroute/shadcn'
import { useForm } from '@tanstack/vue-form'
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Modal } from '../../../components'
import { useMe } from '../../../composables'
import { enter } from '../../../utils'

const { t } = useI18n()
const { isMobile } = useSidebar()
const { me, tenant } = useMe()
const open = ref(false)
const target = ref<number>()
const creating = ref(false)

const list = ingest.useListTenants({ query: { enabled: open, staleTime: 60_000 } })
const tenants = computed(() => list.data.value?.tenants ?? [])
const locked = computed(() => Boolean(me.value?.impersonation))

const select = reactive(
  ingest.useSelectTenant({
    mutation: {
      onSuccess: (_, { tenant: id }) =>
        enter(id).catch(() => {
          target.value = undefined
          toast.error(t('shell.tenant.failed'))
        }),
      onError: () => (target.value = undefined),
    },
  }),
)

const create = reactive(ingest.useCreateTenant({ mutation: { onSuccess: (created) => switchTo(created.id) } }))

function switchTo(id: number) {
  if (id === tenant.value?.id || target.value) return
  target.value = id
  select.mutate({ tenant: id })
}

const form = useForm({
  defaultValues: { name: '', slug: '' },
  validators: { onSubmit: models.ingest.TenantDraft },
  onSubmit: ({ value }) => create.mutate({ data: { name: value.name.trim(), slug: value.slug.trim() } }, { onError: (error) => form.setErrorMap({ onSubmit: { fields: violations(error) } }) }),
})
const ready = form.useSelector((state) => state.canSubmit)

function start() {
  form.reset()
  create.reset()
  creating.value = true
}

const choose = (item: models.ingest.Tenant) => switchTo(item.id)
</script>

<template>
  <SidebarMenu>
    <SidebarMenuItem>
      <DropdownMenu v-model:open="open">
        <DropdownMenuTrigger as-child :disabled="locked">
          <SidebarMenuButton size="lg" :tooltip="tenant?.name" class="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground">
            <span class="grid aspect-square size-8 shrink-0 place-items-center rounded-lg bg-foreground text-background">
              <Logo class="size-5" />
            </span>
            <span class="grid min-w-0 flex-1 text-left leading-tight">
              <span class="truncate text-sm font-semibold">{{ tenant?.name ?? t('app.name') }}</span>
              <span class="truncate text-xs text-muted-foreground">{{ tenant?.address ?? '' }}</span>
            </span>
            <ChevronsUpDown v-if="!locked" class="ml-auto text-muted-foreground" />
          </SidebarMenuButton>
        </DropdownMenuTrigger>
        <DropdownMenuContent class="w-(--reka-dropdown-menu-trigger-width) min-w-60" align="start" :side="isMobile ? 'bottom' : 'right'" :side-offset="4">
          <DropdownMenuLabel class="text-xs font-normal text-muted-foreground">
            {{ t('shell.tenant.switch') }}
          </DropdownMenuLabel>
          <div v-if="list.isPending.value" class="space-y-1 p-1">
            <Skeleton v-for="index in 2" :key="index" class="h-8 w-full" />
          </div>
          <DropdownMenuItem v-for="item in tenants" :key="item.id" class="gap-2 py-1.5" @select.prevent="choose(item)">
            <Avatar class="size-6 rounded-md" aria-hidden="true">
              <AvatarFallback class="rounded-md text-xs font-semibold" :style="{ background: wash(accent(item.name)), color: accent(item.name) }">
                {{ [...item.name][0] }}
              </AvatarFallback>
            </Avatar>
            <span class="min-w-0 flex-1 truncate">{{ item.name }}</span>
            <Spinner v-if="target === item.id" />
            <Badge v-else-if="item.status === 'invited'" variant="outline">{{ t('status.invited') }}</Badge>
            <Check v-else-if="item.id === tenant?.id" class="text-primary" />
          </DropdownMenuItem>
          <DropdownMenuSeparator />
          <DropdownMenuItem class="gap-2 py-1.5" @select="start">
            <span class="grid size-6 shrink-0 place-items-center rounded-md border border-dashed">
              <Plus class="size-3.5" />
            </span>
            {{ t('shell.tenant.create') }}
          </DropdownMenuItem>
        </DropdownMenuContent>
      </DropdownMenu>
    </SidebarMenuItem>
  </SidebarMenu>
  <Modal
    v-model:open="creating"
    :title="t('shell.tenant.create')"
    :description="t('shell.tenant.createNote')"
    :action="t('shell.tenant.create')"
    :busy="create.isPending || Boolean(target)"
    :disabled="!ready"
    @submit="form.handleSubmit()"
  >
    <FieldGroup>
      <form.Field v-slot="{ field }" name="name">
        <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
          <FieldLabel :for="field.name">
            {{ t('shell.tenant.name') }}
          </FieldLabel>
          <Input
            :id="field.name"
            :model-value="field.state.value"
            :aria-invalid="field.state.meta.errors.length > 0"
            @update:model-value="(value) => field.handleChange(String(value))"
            @blur="field.handleBlur"
          />
          <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
        </Field>
      </form.Field>
      <form.Field v-slot="{ field }" name="slug">
        <Field :data-invalid="field.state.meta.errors.length > 0 || undefined">
          <FieldLabel :for="field.name">
            {{ t('shell.tenant.slug') }}
          </FieldLabel>
          <Input
            :id="field.name"
            :model-value="field.state.value"
            class="font-mono"
            :aria-invalid="field.state.meta.errors.length > 0"
            @update:model-value="(value) => field.handleChange(String(value))"
            @blur="field.handleBlur"
          />
          <FieldError v-if="field.state.meta.errors.length" :errors="field.state.meta.errors" />
          <FieldDescription v-else>
            {{ t('shell.tenant.slugNote') }}
          </FieldDescription>
        </Field>
      </form.Field>
    </FieldGroup>
  </Modal>
</template>
