import type { Tone } from '@skillroute/components'
import type { Component } from 'vue'
import type { Area, Screen } from '../../../viewer'
import {
  Boxes,
  Building2,
  ClipboardCheck,
  Eye,
  FlaskConical,
  FolderTree,
  Gauge,
  GitBranch,
  HeartPulse,
  House,
  Library,
  Orbit,
  Route,
  Server,
  ShieldCheck,
  Upload,
  UserRound,
} from '@lucide/vue'
import { linkOptions, useMatches } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { diagnoses, namespaces, pending, proposals, skills, sources, user, within } from '../../../samples'
import { allowed, reviewable } from '../../../viewer'

const loose = { includeSearch: false }

const areas = [
  {
    key: 'library',
    icon: Library,
    pages: [
      { key: 'overview', page: 'overview', icon: House, link: linkOptions({ to: '/', activeOptions: { exact: true, includeSearch: false } }) },
      { key: 'skills', page: 'skills', icon: Boxes, link: linkOptions({ to: '/skills', activeOptions: loose }) },
      { key: 'atlas', page: 'atlas', icon: Orbit, link: linkOptions({ to: '/atlas', activeOptions: loose }) },
      { key: 'sources', page: 'sources', icon: GitBranch, link: linkOptions({ to: '/sources', activeOptions: loose }) },
      { key: 'upload', page: 'upload', icon: Upload, link: linkOptions({ to: '/upload' }) },
    ],
  },
  {
    key: 'review',
    icon: ClipboardCheck,
    pages: [
      { key: 'versions', page: 'reviews', icon: ClipboardCheck, link: linkOptions({ to: '/reviews', search: { tab: 'versions' } }) },
      { key: 'visibility', page: 'reviews', icon: Eye, link: linkOptions({ to: '/reviews', search: { tab: 'visibility' } }) },
    ],
  },
  {
    key: 'governance',
    icon: Gauge,
    pages: [
      { key: 'health', page: 'health', icon: HeartPulse, link: linkOptions({ to: '/health', activeOptions: loose }) },
      { key: 'debug', page: 'debug', icon: Route, link: linkOptions({ to: '/debug' }) },
      { key: 'evals', page: 'evals', icon: FlaskConical, link: linkOptions({ to: '/evals', activeOptions: loose }) },
    ],
  },
  {
    key: 'admin',
    icon: ShieldCheck,
    pages: [
      { key: 'namespaces', page: 'namespaces', icon: Building2, link: linkOptions({ to: '/namespaces', activeOptions: loose }) },
      { key: 'ops', page: 'ops', icon: Server, link: linkOptions({ to: '/ops' }) },
    ],
  },
] as const satisfies ReadonlyArray<{ key: Area; icon: Component; pages: ReadonlyArray<{ key: string; page: Screen; icon: Component; link: object }> }>

const actions = [
  { key: 'upload', page: 'upload', icon: Upload, link: linkOptions({ to: '/upload' }) },
  { key: 'bind', page: 'sources', icon: GitBranch, link: linkOptions({ to: '/sources' }) },
  { key: 'debug', page: 'debug', icon: Route, link: linkOptions({ to: '/debug' }) },
] as const satisfies ReadonlyArray<{ key: string; page: Screen; icon: Component; link: object }>

export function useAreas() {
  const { t } = useI18n()
  return computed(() => {
    const badges: Record<string, { count: number; tone: Tone }> = {
      skills: { count: skills.length, tone: 'blue' },
      sources: { count: sources.length, tone: 'blue' },
      versions: { count: pending.filter((item) => reviewable(item.visibility)).length, tone: 'red' },
      visibility: { count: proposals.length, tone: 'red' },
      health: { count: diagnoses.length, tone: 'red' },
      namespaces: { count: namespaces.length, tone: 'blue' },
    }
    const pinned = user.pinned.map((prefix) => ({
      key: prefix,
      label: prefix,
      icon: namespaces.find((item) => item.prefix === prefix)?.owner === 'user' ? UserRound : FolderTree,
      link: linkOptions({ to: '/skills', search: { namespace: prefix } }),
      badge: { count: skills.filter((skill) => within(skill.uri, prefix)).length, tone: 'blue' as Tone },
    }))
    return areas
      .map((area) => {
        const pages = area.pages.filter((item) => allowed(item.page)).map((item) => ({ key: item.key, label: t(`shell.pages.${item.key}`), icon: item.icon, link: item.link, badge: badges[item.key] }))
        const sections = [
          { key: 'main', label: t('shell.sections.main'), entries: pages },
          ...(area.key === 'library' && allowed('skills') ? [{ key: 'namespaces', label: t('shell.sections.namespaces'), entries: pinned }] : []),
        ]
        return { key: area.key, label: t(`shell.areas.${area.key}`), icon: area.icon, home: pages[0]?.link, sections }
      })
      .filter((area) => area.home)
  })
}

export function useActions() {
  const { t } = useI18n()
  return computed(() => actions.filter((action) => allowed(action.page)).map((action) => ({ key: action.key, label: t(`shell.actions.${action.key}`), icon: action.icon, link: action.link })))
}

export function useArea() {
  const matches = useMatches()
  const visible = useAreas()
  return computed(() => {
    const key = matches.value.map((match) => match.staticData.area).filter(Boolean).at(-1)
    return visible.value.find((area) => area.key === key) ?? visible.value[0]!
  })
}

export function usePage() {
  const matches = useMatches()
  return computed(() => matches.value.map((match) => match.staticData.page).filter(Boolean).at(-1))
}
