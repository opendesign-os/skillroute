import type { Component } from 'vue'
import {
  Activity,
  Boxes,
  ClipboardCheck,
  FileClock,
  FlaskConical,
  FolderTree,
  Gauge,
  GitBranch,
  Globe,
  HeartPulse,
  House,
  Inbox,
  KeyRound,
  Library,
  ListTree,
  Orbit,
  Route,
  ScanSearch,
  Server,
  Settings,
  ShieldCheck,
  SlidersHorizontal,
  ToggleRight,
  Upload,
  UserRound,
  Users,
  UsersRound,
  Building2,
  ChartColumn,
} from '@lucide/vue'
import { ingest } from '@skillroute/queries'
import { linkOptions, useMatches, useParams } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMe } from '../../../composables'
import { digest } from '../../../utils'

export type Area = 'library' | 'review' | 'governance' | 'admin' | 'account'

export type Screen =
  | 'overview'
  | 'skills'
  | 'atlas'
  | 'skill'
  | 'version'
  | 'sources'
  | 'upload'
  | 'reviews'
  | 'requests'
  | 'usage'
  | 'health'
  | 'calls'
  | 'availability'
  | 'debug'
  | 'evals'
  | 'namespaces'
  | 'namespace'
  | 'checks'
  | 'members'
  | 'groups'
  | 'roles'
  | 'keys'
  | 'audits'
  | 'settings'
  | 'tenants'
  | 'ops'
  | 'account'

type Access = ReturnType<typeof useMe>

const anyone = () => true

export const gates: Partial<Record<Screen | 'versions' | 'visibility', (access: Access) => boolean>> = {
  sources: ({ held }) => held('skills.sources.write'),
  upload: ({ held }) => held('skills.versions.write'),
  versions: ({ held, granted }) => granted('skills.versions.review') || held('skills.public.review'),
  visibility: ({ held }) => held('skills.public.review'),
  reviews: ({ held }) => held('skills.versions.review') || held('skills.public.review'),
  usage: ({ held }) => held('skills.stats.read'),
  health: ({ held }) => held('skills.stats.read'),
  calls: ({ held }) => held('skills.calls.read'),
  availability: ({ granted }) => granted('skills.availability.write') || granted('iam.audits.read'),
  evals: ({ held }) => held('skills.evals.read'),
  namespaces: ({ granted }) => granted('iam.bindings.read'),
  namespace: ({ granted }) => granted('iam.bindings.read'),
  checks: ({ granted }) => granted('iam.bindings.read'),
  members: ({ granted }) => granted('iam.members.read'),
  groups: ({ held }) => held('iam.groups.read'),
  roles: ({ held }) => held('iam.roles.read'),
  keys: ({ held }) => held('iam.keys.read'),
  audits: ({ granted }) => granted('iam.audits.read'),
  settings: ({ covers, tenant }) => covers('iam.settings.read', tenant.value?.address ?? ''),
  tenants: ({ covers }) => covers('iam.platform.write', '*'),
  ops: ({ held }) => held('skills.derived.rebuild'),
}

const loose = { includeSearch: false }

const areas = [
  {
    key: 'library',
    icon: Library,
    pages: [
      { key: 'overview', icon: House, link: linkOptions({ to: '/', activeOptions: { exact: true, includeSearch: false } }) },
      { key: 'skills', icon: Boxes, link: linkOptions({ to: '/skills', activeOptions: loose }) },
      { key: 'atlas', icon: Orbit, link: linkOptions({ to: '/atlas', activeOptions: loose }) },
      { key: 'sources', icon: GitBranch, link: linkOptions({ to: '/sources', activeOptions: loose }) },
      { key: 'upload', icon: Upload, link: linkOptions({ to: '/upload' }) },
    ],
  },
  {
    key: 'review',
    icon: ClipboardCheck,
    pages: [
      { key: 'versions', icon: ClipboardCheck, link: linkOptions({ to: '/reviews', search: { tab: 'versions' } }) },
      { key: 'visibility', icon: Globe, link: linkOptions({ to: '/reviews', search: { tab: 'visibility' } }) },
      { key: 'requests', icon: Inbox, link: linkOptions({ to: '/requests', activeOptions: loose }) },
    ],
  },
  {
    key: 'governance',
    icon: Gauge,
    pages: [
      { key: 'usage', icon: ChartColumn, link: linkOptions({ to: '/usage', activeOptions: loose }) },
      { key: 'health', icon: HeartPulse, link: linkOptions({ to: '/health', activeOptions: loose }) },
      { key: 'calls', icon: Activity, link: linkOptions({ to: '/calls', activeOptions: loose }) },
      { key: 'availability', icon: ToggleRight, link: linkOptions({ to: '/availability' }) },
      { key: 'debug', icon: Route, link: linkOptions({ to: '/debug' }) },
      { key: 'evals', icon: FlaskConical, link: linkOptions({ to: '/evals', activeOptions: loose }) },
    ],
  },
  {
    key: 'admin',
    icon: ShieldCheck,
    pages: [
      { key: 'namespaces', icon: FolderTree, link: linkOptions({ to: '/namespaces', activeOptions: loose }) },
      { key: 'checks', icon: ScanSearch, link: linkOptions({ to: '/checks' }) },
      { key: 'members', icon: Users, link: linkOptions({ to: '/members', activeOptions: loose }) },
      { key: 'groups', icon: UsersRound, link: linkOptions({ to: '/groups', activeOptions: loose }) },
      { key: 'roles', icon: ListTree, link: linkOptions({ to: '/roles', activeOptions: loose }) },
      { key: 'keys', icon: KeyRound, link: linkOptions({ to: '/keys', activeOptions: loose }) },
      { key: 'audits', icon: FileClock, link: linkOptions({ to: '/audits', activeOptions: loose }) },
      { key: 'settings', icon: SlidersHorizontal, link: linkOptions({ to: '/settings' }) },
      { key: 'tenants', icon: Building2, link: linkOptions({ to: '/tenants', activeOptions: loose }) },
      { key: 'ops', icon: Server, link: linkOptions({ to: '/ops' }) },
    ],
  },
  {
    key: 'account',
    icon: UserRound,
    pages: [{ key: 'account', icon: Settings, link: linkOptions({ to: '/account' }) }],
  },
] as const satisfies ReadonlyArray<{ key: Area; icon: Component; pages: ReadonlyArray<{ key: keyof typeof gates | Screen; icon: Component; link: { to: string } }> }>

const actions = [
  { key: 'upload', icon: Upload, link: linkOptions({ to: '/upload' }), gate: gates.upload },
  { key: 'bind', icon: GitBranch, link: linkOptions({ to: '/sources' }), gate: gates.sources },
  { key: 'debug', icon: Route, link: linkOptions({ to: '/debug' }), gate: anyone },
] as const

export function useQueue() {
  const access = useMe()
  const reviews = ingest.useListReviews({ query: { staleTime: 60_000, enabled: () => gates.reviews!(access) } })
  const requests = ingest.useListRequests({ status: 'pending', limit: 100 }, { query: { staleTime: 60_000 } })
  return computed(() => {
    const approvals = reviews.data.value?.approvals ?? []
    const pending = requests.data.value?.requests ?? []
    const self = access.member.value?.id
    return {
      versions: approvals.filter((item) => item.version),
      visibility: approvals.filter((item) => !item.version),
      decisions: pending.filter((item) => item.member_id !== self),
      mine: pending.filter((item) => item.member_id === self),
    }
  })
}

export function useAreas() {
  const { t } = useI18n()
  const access = useMe()
  const queue = useQueue()
  const counts = computed<Record<string, number>>(() => ({ versions: queue.value.versions.length, visibility: queue.value.visibility.length, requests: queue.value.decisions.length }))
  return computed(() =>
    areas
      .map((area) => {
        const pages = area.pages
          .filter((item) => (gates[item.key] ?? anyone)(access))
          .map((item) => ({ key: item.key, label: t(`shell.pages.${item.key}`), icon: item.icon, link: item.link, count: counts.value[item.key] ?? 0 }))
        return { key: area.key, label: t(`shell.areas.${area.key}`), icon: area.icon, home: pages[0]?.link, pages }
      })
      .filter((area) => area.pages.length),
  )
}

export function useActions() {
  const { t } = useI18n()
  const access = useMe()
  return computed(() => actions.filter((action) => action.gate!(access)).map((action) => ({ key: action.key, label: t(`shell.actions.${action.key}`), icon: action.icon, link: action.link })))
}

export function usePage() {
  const matches = useMatches()
  return computed(() => matches.value.map((match) => match.staticData.page).filter(Boolean).at(-1))
}

export function useArea() {
  const matches = useMatches()
  const all = useAreas()
  return computed(() => {
    const key = matches.value.map((match) => match.staticData.area).filter(Boolean).at(-1)
    return all.value.find((area) => area.key === key) ?? all.value[0]!
  })
}

export function useCrumbs() {
  const { t } = useI18n()
  const page = usePage()
  const params = useParams({ strict: false })
  return computed(() => {
    const { skill = '', version = '', namespace = '' } = params.value
    if (page.value === 'skill') return [{ label: t('shell.pages.skills'), link: linkOptions({ to: '/skills' }) }, { label: skill }]
    if (page.value === 'version') {
      return [
        { label: t('shell.pages.skills'), link: linkOptions({ to: '/skills' }) },
        { label: skill, link: linkOptions({ to: '/skills/$skill', params: { skill } }) },
        { label: digest(version) },
      ]
    }
    if (page.value === 'namespace') return [{ label: t('shell.pages.namespaces'), link: linkOptions({ to: '/namespaces' }) }, { label: namespace }]
    return page.value ? [{ label: t(`shell.pages.${page.value}`) }] : []
  })
}
