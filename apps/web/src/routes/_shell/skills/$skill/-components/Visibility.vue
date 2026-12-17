<script setup lang="ts">
import type * as models from '@skillroute/models'
import { Enum } from '@skillroute/components'
import { useOptions } from '@skillroute/composables'
import { ingest } from '@skillroute/queries'
import { Badge, Button, Spinner, ToggleGroup, ToggleGroupItem } from '@skillroute/shadcn'
import { computed, reactive, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Confirm } from '../../../../../components'
import { affected, personal } from '../../../../../utils'
import { useSkill } from './skill'

type Visibility = models.ingest.Skill['visibility']

const props = defineProps<{ skill: string }>()

const { t } = useI18n()
const { path, key, detail, can } = useSkill(() => props.skill)
const choices = useOptions('visibility', ['private', 'internal', 'public'] as const)

const own = computed(() => personal(path.value))
const managed = computed(() => can('skills.skills.manage') && !own.value)

const visibility = reactive(ingest.useSetVisibility({
  mutation: {
    meta: {
      invalidates: affected,
      success: (_result: unknown, { data }: { data: { visibility: Visibility } }) => {
        if (data.visibility === detail.value?.visibility) return { key: 'skill.access.withdrawn' }
        if (data.visibility === 'public') return { key: 'skill.access.submitted' }
        return { key: 'skill.access.changed', params: { visibility: t(`visibility.${data.visibility}`) } }
      },
    },
  },
}))
const publicizing = ref(false)

function apply(value: Visibility) {
  visibility.mutate({ skill: key.value, data: { visibility: value } }, { onSuccess: () => (publicizing.value = false) })
}

function choose(value: Visibility) {
  if (value === detail.value?.visibility) return
  if (value === 'public') publicizing.value = true
  else apply(value)
}
</script>

<template>
  <div v-if="detail" class="space-y-2">
    <div class="flex flex-wrap items-center gap-2">
      <ToggleGroup v-if="managed" type="single" variant="segment" :spacing="1" :model-value="detail.visibility" :aria-label="t('term.visibility')" class="rounded-full bg-foreground/6 p-0.5" @update:model-value="(value) => value && choose(value as Visibility)">
        <ToggleGroupItem v-for="option in choices" :key="option.value" :value="option.value" :disabled="visibility.isPending">
          {{ option.label }}
        </ToggleGroupItem>
      </ToggleGroup>
      <Enum v-else kind="visibility" :value="detail.visibility" />
      <Spinner v-if="visibility.isPending" class="text-muted-foreground" />
      <span class="text-muted-foreground">{{ own ? t('skill.access.personal') : t(`skill.access.audience.${detail.visibility}`) }}</span>
    </div>
    <div v-if="detail.requested" class="flex flex-wrap items-center gap-2">
      <Badge variant="blue" dot>
        {{ t('skill.access.pending') }}
      </Badge>
      <Button v-if="managed" variant="ghost" size="xs" :disabled="visibility.isPending" @click="apply(detail.visibility)">
        {{ t('skill.access.withdraw') }}
      </Button>
    </div>
    <p v-if="managed" class="text-xs text-muted-foreground">
      {{ t('skill.access.note') }}
    </p>
    <Confirm
      v-model:open="publicizing"
      :title="t('skill.access.public', { uri: path })"
      :description="t('skill.access.publicNote')"
      :action="t('skill.access.submit')"
      :busy="visibility.isPending"
      @confirm="apply('public')"
    />
  </div>
</template>
