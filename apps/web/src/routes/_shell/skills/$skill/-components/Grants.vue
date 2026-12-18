<script setup lang="ts">
import type * as models from '@skillroute/models'
import { UserRoundCheck } from '@lucide/vue'
import { Enum, Notice, Picker } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Badge, Button, Item, ItemActions, ItemContent, ItemGroup, ItemSeparator, ItemTitle } from '@skillroute/shadcn'
import { Link } from '@tanstack/vue-router'
import { computed, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Problem } from '../../../../../components'
import { presets, useGrants } from './grants'
import { useSkill } from './skill'

const props = withDefaults(defineProps<{ skill: string; editable?: boolean }>(), { editable: false })

const { t } = useI18n()
const { path } = useSkill(() => props.skill)
const { query, bindings, principal, role, days, expiry, origin, draft } = useGrants(path)
const choices = useOptions('role', presets)

const create = reactive(ingest.useCreateBinding({ mutation: { meta: { invalidates: [['bindings']] } } }))
const drop = reactive(ingest.useDeleteBinding({ mutation: { meta: { invalidates: [['bindings']] } } }))
const busy = computed(() => create.isPending || drop.isPending)

const changeable = (binding: models.ingest.Binding) => props.editable && !binding.inherited && binding.role_type === 'preset' && binding.effect === 'allow'

function remove(binding: models.ingest.Binding) {
  drop.mutate({ binding: binding.id }, {
    onSuccess: () => toast.success(t('share.removed', { principal: principal(binding) }), { action: { label: t('ui.undo'), onClick: () => create.mutate({ data: draft(binding) }) } }),
  })
}

function change(binding: models.ingest.Binding, slug: string) {
  if (slug === binding.role_id) return
  create.mutate({ data: { ...draft(binding), role_id: slug } }, {
    onSuccess: (created) =>
      drop.mutate({ binding: binding.id }, {
        onSuccess: () =>
          toast.success(t('share.changed', { principal: principal(binding), role: t(`role.${slug}`) }), {
            action: { label: t('ui.undo'), onClick: () => create.mutate({ data: draft(binding) }, { onSuccess: () => drop.mutate({ binding: created.id }) }) },
          }),
      }),
  })
}
</script>

<template>
  <Problem v-if="query.isError.value" :error="query.error.value" @retry="query.refetch()" />
  <ItemGroup v-else-if="bindings.length">
    <template v-for="(binding, index) in bindings" :key="binding.id">
      <ItemSeparator v-if="index" class="my-2.5" />
      <Item size="sm" class="gap-x-3 gap-y-1 p-0">
        <ItemContent class="min-w-0 gap-0.5">
          <ItemTitle class="w-full truncate">
            {{ principal(binding) }}
          </ItemTitle>
          <span class="flex flex-wrap items-center gap-1.5 text-xs text-muted-foreground">
            <Enum kind="principal" :value="binding.principal_type" />
            <Enum v-if="binding.effect === 'deny'" kind="effect" value="deny" />
            <span v-if="binding.exceptions.length">{{ t('share.exceptions', { n: binding.exceptions.length }) }}</span>
            <template v-if="origin(binding)">
              <Badge variant="gray">{{ t('share.inherited') }}</Badge>
              <Link to="/namespaces/$namespace" :params="{ namespace: origin(binding)! }" class="hover:underline">{{ origin(binding) }}</Link>
            </template>
          </span>
        </ItemContent>
        <ItemActions>
          <Picker v-if="changeable(binding)" :model-value="binding.role_id" :options="choices" :label="t('share.role')" class="w-32" :disabled="busy" @update:model-value="(slug) => change(binding, slug)" />
          <span v-else class="text-[13px]">{{ role(binding) }}</span>
          <span class="w-24 text-right text-xs" :class="(days(binding) ?? 99) <= 3 ? 'text-bad' : 'text-muted-foreground'">{{ expiry(binding) }}</span>
          <Button v-if="editable && !binding.inherited" variant="ghost" size="xs" class="text-bad hover:text-bad" :disabled="busy" @click="remove(binding)">
            {{ t('ui.remove') }}
          </Button>
        </ItemActions>
      </Item>
    </template>
  </ItemGroup>
  <Notice v-else :icon="UserRoundCheck" :description="t('share.none')" />
</template>
