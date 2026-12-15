<script setup lang="ts">
import { CircleCheck, CircleOff } from '@lucide/vue'
import { Panel } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import { Visibility } from '@skillroute/models/ingest'
import { invalid } from '@skillroute/queries'
import { Badge } from '@skillroute/shadcn/components/badge'
import { Button } from '@skillroute/shadcn/components/button'
import { Field, FieldContent, FieldDescription, FieldError, FieldLabel } from '@skillroute/shadcn/components/field'
import { Input } from '@skillroute/shadcn/components/input'
import { Item, ItemActions, ItemContent, ItemDescription, ItemMedia, ItemTitle } from '@skillroute/shadcn/components/item'
import { Spinner } from '@skillroute/shadcn/components/spinner'
import { Switch } from '@skillroute/shadcn/components/switch'
import { ToggleGroup, ToggleGroupItem } from '@skillroute/shadcn/components/toggle-group'
import { useSetVisibility, useUpdateSkill } from '@skillroute/queries/ingest'
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { toast } from 'vue-sonner'
import { Confirm } from '../../../../../components'
import { isUri, refresh, short, uriOf } from '../../../../../utils'
import { useSkill } from './skill'

const props = defineProps<{ skill: string }>()

const { t } = useI18n()
const { path, key, detail } = useSkill(() => props.skill)

const visibilities = useOptions('visibility', Visibility.shape.visibility.options)
const visibility = reactive(useSetVisibility({ mutation: { onSuccess: refresh } }))
const publicizing = ref(false)

function apply(value: Visibility['visibility'], message: string) {
  visibility.mutate({ skill: key.value, data: { visibility: value } }, { onSuccess: () => toast.success(message) })
}

function choose(value: Visibility['visibility']) {
  if (value === detail.value?.visibility) return
  if (value === 'public') publicizing.value = true
  else apply(value, t('skill.settings.changed', { visibility: value }))
}

function publicize() {
  visibility.mutate({ skill: key.value, data: { visibility: 'public' } }, {
    onSuccess: () => {
      toast.success(t('skill.settings.submitted'))
      publicizing.value = false
    },
  })
}

const update = reactive(useUpdateSkill({ mutation: { onSuccess: refresh } }))
const successor = ref(detail.value?.successor ? short(detail.value.successor) : '')
const deprecating = ref(false)
const malformed = computed(() => !!successor.value.trim() && !isUri(successor.value))

function list(listed: boolean) {
  update.mutate({ skill: key.value, data: { listed } }, { onSuccess: () => toast.success(t(listed ? 'skill.settings.shown' : 'skill.settings.hidden')) })
}

function deprecate() {
  const target = successor.value.trim()
  update.mutate({ skill: key.value, data: { status: 'deprecated', successor: target ? uriOf(target) : undefined } }, {
    onSuccess: () => toast.success(t('skill.settings.deprecated')),
    onSettled: () => (deprecating.value = false),
  })
}

function reactivate() {
  update.mutate({ skill: key.value, data: { status: 'active', successor: '' } }, { onSuccess: () => toast.success(t('skill.settings.reactivated')) })
}
</script>

<template>
  <div v-if="detail" class="flex flex-col gap-4">
    <div class="grid items-start gap-4 xl:grid-cols-2">
      <Panel :title="t('skill.settings.visibility')">
        <Field>
          <FieldLabel>{{ t('term.visibility') }}</FieldLabel>
          <div class="flex items-center gap-2">
            <ToggleGroup type="single" variant="segment" :spacing="1" :model-value="detail.visibility" :aria-label="t('term.visibility')" @update:model-value="(value) => value && choose(value as Visibility['visibility'])">
              <ToggleGroupItem v-for="option in visibilities" :key="option.value" :value="option.value">
                {{ option.label }}
              </ToggleGroupItem>
            </ToggleGroup>
            <Spinner v-if="visibility.isPending" class="text-muted-foreground" />
          </div>
          <FieldDescription>{{ t('skill.settings.visibilityNote') }}</FieldDescription>
        </Field>
        <div v-if="detail.requested" class="flex flex-wrap items-center gap-2">
          <Badge variant="blue" dot>
            {{ t('skill.settings.pending') }}
          </Badge>
          <Button variant="ghost" size="xs" :disabled="visibility.isPending" @click="apply(detail.visibility, t('skill.settings.cancelled'))">
            {{ t('skill.settings.cancel') }}
          </Button>
        </div>
      </Panel>
      <Panel :title="t('skill.settings.listed')">
        <Field orientation="horizontal">
          <FieldContent>
            <FieldLabel for="listed">
              {{ t('skill.settings.listed') }}
            </FieldLabel>
            <FieldDescription>{{ t('skill.settings.listedNote') }}</FieldDescription>
          </FieldContent>
          <Switch id="listed" :model-value="detail.listed" :disabled="update.isPending" @update:model-value="list" />
        </Field>
      </Panel>
    </div>

    <Item v-if="detail.status === 'active'" variant="outline" class="flex-wrap items-start border-bad/25 bg-bad/3">
      <ItemMedia class="grid size-9 place-items-center rounded-full bg-bad/10 text-bad">
        <CircleOff class="size-4" />
      </ItemMedia>
      <ItemContent>
        <ItemTitle class="text-[15px] font-semibold">
          {{ t('skill.settings.deprecate') }}
        </ItemTitle>
        <ItemDescription>{{ t('skill.settings.deprecateNote') }}</ItemDescription>
      </ItemContent>
      <ItemActions class="items-start">
        <Field class="w-64">
          <Input
            v-model="successor"
            class="h-8 text-[13px] shadow-none"
            :placeholder="t('skill.settings.successorHint')"
            :aria-label="t('skill.settings.successor')"
            :aria-invalid="malformed || !!invalid(update.error)['body.successor']"
          />
          <FieldError v-if="malformed" :errors="[t('skill.settings.malformed')]" />
          <FieldError v-else-if="invalid(update.error)['body.successor']" :errors="[invalid(update.error)['body.successor']]" />
        </Field>
        <Button variant="outline" size="sm" class="border-bad/30 text-bad hover:bg-bad/5 hover:text-bad" :disabled="malformed" @click="deprecating = true">
          {{ t('skill.settings.deprecate') }}
        </Button>
      </ItemActions>
    </Item>
    <Item v-else variant="outline">
      <ItemMedia class="grid size-9 place-items-center rounded-full bg-good/10 text-good">
        <CircleCheck class="size-4" />
      </ItemMedia>
      <ItemContent>
        <ItemTitle class="text-[15px] font-semibold">
          {{ t('skill.settings.reactivate') }}
        </ItemTitle>
        <ItemDescription>{{ t('skill.settings.reactivateNote') }}</ItemDescription>
      </ItemContent>
      <ItemActions>
        <Button variant="outline" size="sm" :disabled="update.isPending" @click="reactivate">
          <Spinner v-if="update.isPending" />
          {{ t('skill.settings.reactivate') }}
        </Button>
      </ItemActions>
    </Item>

    <Confirm
      v-model:open="publicizing"
      :title="t('skill.settings.public', { uri: path })"
      :detail="t('skill.settings.publicDetail')"
      :action="t('skill.settings.submit')"
      :busy="visibility.isPending"
      @confirm="publicize"
    />
    <Confirm
      v-model:open="deprecating"
      :title="t('skill.settings.confirm', { uri: path })"
      :detail="t('skill.settings.confirmDetail')"
      :action="t('skill.settings.deprecate')"
      :busy="update.isPending"
      @confirm="deprecate"
    />
  </div>
</template>
