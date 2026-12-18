<script setup lang="ts">
import type { ApiError } from '@skillroute/queries'
import { ArrowRight, ArrowRightLeft, CircleOff, ClipboardCheck, Copy, Ellipsis, FlaskConical, SearchX, Share2, ShieldX, Trash2, Undo2 } from '@lucide/vue'
import { Enum, Menu, Notice, Page } from '@skillroute/components'
import { useCopy, useLabel, useOptions } from '@skillroute/composables'
import * as models from '@skillroute/models'
import { ingest } from '@skillroute/queries'
import { Alert, AlertDescription, AlertTitle, Badge, Button, Skeleton, Tabs, TabsContent, TabsList, TabsTrigger } from '@skillroute/shadcn'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Problem, Verdict } from '../../../../components'
import { useMe, useSearchParams } from '../../../../composables'
import { absolute, personal, short } from '../../../../utils'
import { Access, History, Move, Overrides, Overview, Remove, Revoke, Settings, Share, Snippets, Trial, Usage, useSkill, Versions } from './-components'

const params = getRouteApi('/_shell/skills/$skill/').useParams()
const { search, update } = useSearchParams('/_shell/skills/$skill/')

const { t } = useI18n()
const copy = useCopy()
const display = useLabel()
const { held } = useMe()
const { path, key, query, detail, versions, can, stable, pointers } = useSkill(() => params.value.skill)
const missing = computed(() => (query.error.value as ApiError | null)?.status === 404)

const version = ingest.useGetVersion(key, () => stable.value ?? '', { query: { enabled: () => Boolean(stable.value) } })
const description = computed(() => (stable.value ? String(version.data.value?.frontmatter?.description ?? '') : ''))

const options = useOptions('skill.tabs', models.SkillTab.options)
const tabs = computed(() =>
  options.value.filter((option) => {
    if (option.value === 'overrides' || option.value === 'history') return can('skills.versions.write')
    if (option.value === 'usage') return held('skills.stats.read')
    if (option.value === 'settings') return can('skills.skills.manage')
    return true
  }),
)
const tab = computed(() => (tabs.value.some((option) => option.value === search.value.tab) ? search.value.tab : 'overview'))

const moving = ref(false)
const trying = ref(false)
const revoking = ref(false)
const removing = ref(false)
const sharing = ref(false)
const shareable = computed(() => can('iam.bindings.write') && !personal(path.value))

const waiting = computed(() => versions.value.find((item) => item.state === 'review'))
const reviewer = computed(() => can(detail.value?.visibility === 'public' ? 'skills.public.review' : 'skills.versions.review'))
const unreviewed = computed(() => versions.value.some((item) => item.state === 'draft' || item.state === 'review'))
const revocable = computed(() => versions.value.some((item) => item.state === 'published' || item.state === 'yanked'))

const menu = computed(() => [
  ...(can('skills.versions.write') ? [{ label: t('skill.menu.move'), icon: ArrowRightLeft, select: () => (moving.value = true) }] : []),
  ...(can('skills.versions.read') && unreviewed.value ? [{ label: t('skill.menu.trial'), icon: FlaskConical, select: () => (trying.value = true) }] : []),
  { label: t('skill.menu.copy'), icon: Copy, select: () => copy(absolute(path.value)) },
  ...(can('skills.skills.manage') && revocable.value ? [{ label: t('skill.menu.revoke'), icon: ShieldX, destructive: true, select: () => (revoking.value = true) }] : []),
  ...(can('skills.skills.manage') && detail.value?.status === 'active' ? [{ label: t('skill.menu.deprecate'), icon: CircleOff, destructive: true, select: () => update({ tab: 'settings' }) }] : []),
  ...(can('skills.skills.manage') ? [{ label: t('skill.remove.title'), icon: Trash2, destructive: true, select: () => (removing.value = true) }] : []),
])
</script>

<template>
  <Page v-if="!detail" :title="path">
    <Notice card v-if="missing" :icon="SearchX" :title="t('skill.missing')" :description="t('skill.missingNote')">
      <Button variant="outline" size="sm" as-child>
        <Link to="/skills">
          {{ t('skill.back') }}
        </Link>
      </Button>
    </Notice>
    <Problem v-else-if="query.isError.value" :error="query.error.value" class="rounded-xl bg-card shadow-card" @retry="query.refetch()" />
    <div v-else class="grid gap-4">
      <Skeleton class="h-9 w-80" />
      <Skeleton class="h-64 w-full rounded-xl" />
    </div>
  </Page>
  <Page v-else :title="path" :description="description">
    <template #badges>
      <Badge v-if="personal(path)" variant="gray">
        {{ t('source.personal') }}
      </Badge>
      <Enum kind="visibility" :value="detail.visibility" />
      <Enum v-if="detail.requested" kind="visibility" value="requested" dot />
      <Enum kind="status" :value="detail.status" dot />
      <Enum v-if="!detail.listed" kind="status" value="unlisted" />
      <Verdict :verdict="detail.availability" />
    </template>
    <template #actions>
      <Button v-for="pointer in pointers" :key="pointer.name" variant="outline" size="sm" class="font-normal shadow-none" :title="pointer.version" as-child>
        <Link to="/skills/$skill/versions/$version" :params="{ skill: path, version: pointer.version }">
          <span class="text-muted-foreground">{{ display('channel', pointer.name) }}</span>
          <ArrowRight class="text-muted-foreground" aria-hidden="true" />
          <span class="font-mono font-medium">{{ pointer.caption }}</span>
        </Link>
      </Button>
      <Button v-if="shareable" variant="outline" size="sm" @click="sharing = true">
        <Share2 />
        {{ t('share.open') }}
      </Button>
      <Button v-if="waiting && reviewer" size="sm" as-child>
        <Link to="/skills/$skill/versions/$version" :params="{ skill: path, version: waiting.id }">
          <ClipboardCheck />
          {{ t('skill.menu.review') }}
        </Link>
      </Button>
      <Menu :items="menu">
        <Button variant="outline" size="icon-sm" :aria-label="t('ui.more')">
          <Ellipsis />
        </Button>
      </Menu>
    </template>

    <Alert v-if="detail.successor">
      <Undo2 />
      <AlertTitle>{{ t('skills.successor', { uri: short(detail.successor) }) }}</AlertTitle>
      <AlertDescription>{{ t('skill.successorNote') }}</AlertDescription>
    </Alert>

    <div class="grid items-start gap-4 xl:grid-cols-[minmax(0,1fr)_20rem]">
      <Tabs :model-value="tab" class="min-w-0 gap-4" @update:model-value="(value) => update({ tab: value as models.SkillTab })">
        <TabsList>
          <TabsTrigger v-for="option in tabs" :key="option.value" :value="option.value" class="px-3">
            {{ option.label }}
          </TabsTrigger>
        </TabsList>
        <TabsContent value="overview">
          <Overview :skill="path" @move="moving = true" />
        </TabsContent>
        <TabsContent value="versions">
          <Versions :skill="path" />
        </TabsContent>
        <TabsContent value="overrides">
          <Overrides :skill="path" />
        </TabsContent>
        <TabsContent value="access">
          <Access :skill="path" @share="sharing = true" />
        </TabsContent>
        <TabsContent value="usage">
          <Usage :skill="path" />
        </TabsContent>
        <TabsContent value="history">
          <History :skill="path" />
        </TabsContent>
        <TabsContent value="settings">
          <Settings :skill="path" @remove="removing = true" />
        </TabsContent>
      </Tabs>
      <Snippets :skill="path" />
    </div>

    <Move v-model:open="moving" :skill="path" />
    <Trial v-model:open="trying" :skill="path" />
    <Revoke v-model:open="revoking" :skill="path" />
    <Remove v-model:open="removing" :skill="path" />
    <Share v-if="shareable" v-model:open="sharing" :skill="path" />
  </Page>
</template>
