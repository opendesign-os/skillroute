<script setup lang="ts">
import { ArrowRight, ArrowRightLeft, CircleOff, ClipboardCheck, Copy, Ellipsis, FlaskConical, SearchX, ShieldX, Undo2 } from '@lucide/vue'
import { Menu, Page } from '@skillroute/components'
import type { ApiError } from '@skillroute/queries'
import { useCopy, useOptions } from '@skillroute/composables'
import { SkillTab } from '@skillroute/models'
import { Alert, AlertDescription, AlertTitle } from '@skillroute/shadcn/components/alert'
import { Badge } from '@skillroute/shadcn/components/badge'
import { Button } from '@skillroute/shadcn/components/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@skillroute/shadcn/components/tabs'
import { getRouteApi, Link } from '@tanstack/vue-router'
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { Notice } from '../../../../components'
import { useEmpty, useSearchParams } from '../../../../composables'
import { short, statuses, uriOf, visibilities } from '../../../../utils'
import { Events, Move, Overrides, Overview, Revoke, Settings, Trial, Versions, useSkill } from './-components'

const params = getRouteApi('/_shell/skills/$skill/').useParams()
const { search, update } = useSearchParams('/_shell/skills/$skill/')

const { t } = useI18n()
const copy = useCopy()
const empty = useEmpty()
const { path, query, listing, detail, access, versions, pointers } = useSkill(() => params.value.skill)
const missing = computed(() => (query.error.value as ApiError | null)?.status === 404)

const options = useOptions('skill.tabs', SkillTab.options)
const tabs = computed(() =>
  options.value.filter((option) => {
    if (option.value === 'settings') return access.can('admin')
    if (option.value === 'overrides' || option.value === 'events') return access.can('write')
    return true
  }),
)
const tab = computed(() => (tabs.value.some((option) => option.value === search.value.tab) ? search.value.tab : 'overview'))

const moving = ref(false)
const trying = ref(false)
const revoking = ref(false)

const waiting = computed(() => versions.value.find((version) => version.state === 'review'))
const unreviewed = computed(() => versions.value.some((version) => version.state === 'draft' || version.state === 'review'))
const revocable = computed(() => versions.value.some((version) => version.state === 'published' || version.state === 'yanked'))

const menu = computed(() => [
  ...(access.can('write') ? [{ label: t('skill.menu.move'), icon: ArrowRightLeft, select: () => (moving.value = true) }] : []),
  ...(access.can('write') && unreviewed.value ? [{ label: t('skill.menu.trial'), icon: FlaskConical, select: () => (trying.value = true) }] : []),
  { label: t('skill.menu.copy'), icon: Copy, select: () => copy(uriOf(path.value)) },
  ...(access.can('admin') && revocable.value ? [{ label: t('skill.menu.revoke'), icon: ShieldX, destructive: true, select: () => (revoking.value = true) }] : []),
  ...(access.can('admin') && detail.value?.status === 'active' ? [{ label: t('skill.menu.deprecate'), icon: CircleOff, destructive: true, select: () => update({ tab: 'settings' }) }] : []),
])
</script>

<template>
  <Page v-if="!detail" :title="path">
    <p v-if="!missing" class="py-10 text-center text-muted-foreground">
      {{ empty(query) }}
    </p>
    <Notice v-else :icon="SearchX" :title="t('skill.missing')" :detail="t('skill.missingDetail')">
      <Button variant="outline" size="sm" as-child>
        <Link to="/skills">
          {{ t('skill.back') }}
        </Link>
      </Button>
    </Notice>
  </Page>
  <Page v-else :title="path" :description="listing?.description">
    <template #actions>
      <Badge :variant="visibilities[detail.visibility]">
        {{ t(`visibility.${detail.visibility}`) }}
      </Badge>
      <Badge v-if="detail.requested" variant="blue" dot>
        {{ t('visibility.requested') }}
      </Badge>
      <Badge :variant="statuses[detail.status]" dot>
        {{ t(`status.${detail.status}`) }}
      </Badge>
      <Badge variant="gray" v-if="!detail.listed">
        {{ t('status.unlisted') }}
      </Badge>
      <Button v-for="pointer in pointers" :key="pointer.name" variant="outline" size="sm" class="font-normal shadow-none" :title="pointer.version" as-child>
        <Link to="/skills/$skill/versions/$version" :params="{ skill: path, version: pointer.version }">
          <span class="text-muted-foreground">{{ pointer.name }}</span>
          <ArrowRight class="text-muted-foreground" aria-hidden="true" />
          <span class="font-mono font-medium">{{ pointer.label }}</span>
        </Link>
      </Button>
      <Button v-if="waiting && access.can('admin')" size="sm" as-child>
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
      <AlertTitle>{{ t('status.successor', { uri: short(detail.successor) }) }}</AlertTitle>
      <AlertDescription>{{ t('skill.successorNote') }}</AlertDescription>
    </Alert>

    <Tabs :model-value="tab" class="gap-4" @update:model-value="(value) => update({ tab: value as SkillTab })">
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
      <TabsContent value="events">
        <Events :skill="path" />
      </TabsContent>
      <TabsContent value="settings">
        <Settings :skill="path" />
      </TabsContent>
    </Tabs>

    <Move v-model:open="moving" :skill="path" />
    <Trial v-model:open="trying" :skill="path" />
    <Revoke v-model:open="revoking" :skill="path" />
  </Page>
</template>
