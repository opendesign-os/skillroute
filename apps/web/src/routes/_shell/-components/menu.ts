import type { Component } from 'vue'
import {
  Activity,
  Boxes,
  Building2,
  ChartColumn,
  ClipboardCheck,
  FileClock,
  FlaskConical,
  FolderTree,
  GitBranch,
  HeartPulse,
  House,
  Inbox,
  KeyRound,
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
  Users,
  UsersRound,
} from '@lucide/vue'
import { ingest } from '@skillroute/queries'
import { linkOptions, useMatches, useParams } from '@tanstack/vue-router'
import { computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useMe } from '../../../composables'
import { digest } from '../../../utils'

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

export const gates: Partial<Record<Screen, (access: Access) => boolean>> = {
  sources: ({ held }) => held('skills.sources.write'),
  upload: ({ held }) => held('skills.versions.write'),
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

const pages = {
  overview: { icon: House, link: linkOptions({ to: '/', activeOptions: { exact: true } }) },
  skills: { icon: Boxes, link: linkOptions({ to: '/skills' }) },
  atlas: { icon: Orbit, link: linkOptions({ to: '/atlas' }) },
  sources: { icon: GitBranch, link: linkOptions({ to: '/sources' }) },
  reviews: { icon: ClipboardCheck, link: linkOptions({ to: '/reviews' }) },
  requests: { icon: Inbox, link: linkOptions({ to: '/requests' }) },
  usage: { icon: ChartColumn, link: linkOptions({ to: '/usage' }) },
  calls: { icon: Activity, link: linkOptions({ to: '/calls' }) },
  health: { icon: HeartPulse, link: linkOptions({ to: '/health' }) },
  evals: { icon: FlaskConical, link: linkOptions({ to: '/evals' }) },
  namespaces: { icon: FolderTree, link: linkOptions({ to: '/namespaces' }) },
  members: { icon: Users, link: linkOptions({ to: '/members' }) },
  groups: { icon: UsersRound, link: linkOptions({ to: '/groups' }) },
  roles: { icon: ListTree, link: linkOptions({ to: '/roles' }) },
  checks: { icon: ScanSearch, link: linkOptions({ to: '/checks' }) },
  keys: { icon: KeyRound, link: linkOptions({ to: '/keys' }) },
  availability: { icon: ToggleRight, link: linkOptions({ to: '/availability' }) },
  audits: { icon: FileClock, link: linkOptions({ to: '/audits' }) },
  settings: { icon: SlidersHorizontal, link: linkOptions({ to: '/settings' }) },
  tenants: { icon: Building2, link: linkOptions({ to: '/tenants' }) },
  ops: { icon: Server, link: linkOptions({ to: '/ops' }) },
  account: { icon: Settings, link: linkOptions({ to: '/account' }) },
} satisfies Partial<Record<Screen, { icon: Component; link: { to: string } }>>

type Page = keyof typeof pages

type Item = 'overview' | 'library' | 'approvals' | 'usage' | 'calls' | 'health' | 'people' | 'permissions' | 'keys' | 'availability' | 'namespaces' | 'audits' | 'settings' | 'tenants' | 'evals' | 'ops'

const sections: Array<{ key: 'workspace' | 'insights' | 'access' | 'governance' | 'platform'; items: Array<{ key: Item; icon: Component; pages: Page[]; details?: Screen[] }> }> = [
  {
    key: 'workspace',
    items: [
      { key: 'overview', icon: House, pages: ['overview'] },
      { key: 'library', icon: Boxes, pages: ['skills', 'atlas', 'sources'], details: ['skill', 'version', 'upload'] },
      { key: 'approvals', icon: ClipboardCheck, pages: ['reviews', 'requests'] },
    ],
  },
  {
    key: 'insights',
    items: [
      { key: 'usage', icon: ChartColumn, pages: ['usage'] },
      { key: 'calls', icon: Activity, pages: ['calls'] },
      { key: 'health', icon: HeartPulse, pages: ['health'] },
    ],
  },
  {
    key: 'access',
    items: [
      { key: 'people', icon: Users, pages: ['members', 'groups'] },
      { key: 'permissions', icon: ShieldCheck, pages: ['roles', 'checks'] },
      { key: 'keys', icon: KeyRound, pages: ['keys'] },
    ],
  },
  {
    key: 'governance',
    items: [
      { key: 'availability', icon: ToggleRight, pages: ['availability'] },
      { key: 'namespaces', icon: FolderTree, pages: ['namespaces'], details: ['namespace'] },
      { key: 'audits', icon: FileClock, pages: ['audits'] },
      { key: 'settings', icon: SlidersHorizontal, pages: ['settings'] },
    ],
  },
  {
    key: 'platform',
    items: [
      { key: 'tenants', icon: Building2, pages: ['tenants'] },
      { key: 'evals', icon: FlaskConical, pages: ['evals'] },
      { key: 'ops', icon: Server, pages: ['ops'] },
    ],
  },
]

const actions = [
  {
    key: 'create',
    items: [
      { key: 'upload', icon: Upload, tone: 'bg-tone-blue text-tone-blue-foreground', link: linkOptions({ to: '/upload' }), gate: gates.upload! },
      { key: 'bind', icon: GitBranch, tone: 'bg-tone-green text-tone-green-foreground', link: linkOptions({ to: '/sources' }), gate: gates.sources! },
    ],
  },
  { key: 'tools', items: [{ key: 'debug', icon: Route, tone: 'bg-tone-orange text-tone-orange-foreground', link: linkOptions({ to: '/debug' }), gate: anyone }] },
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

export function usePage() {
  const matches = useMatches()
  return computed(() => matches.value.map((match) => match.staticData.page).filter(Boolean).at(-1))
}

export function useMenu() {
  const { t } = useI18n()
  const access = useMe()
  const page = usePage()
  return computed(() =>
    sections
      .map((section) => ({
        key: section.key,
        label: t(`shell.sections.${section.key}`),
        items: section.items
          .map((item) => {
            const children = item.pages
              .filter((key) => (gates[key] ?? anyone)(access))
              .map((key) => ({ key, label: t(`shell.pages.${key}`), icon: pages[key].icon, link: pages[key].link, active: key === page.value }))
            const active = children.some((child) => child.active) || Boolean(page.value && item.details?.includes(page.value))
            return { key: item.key, label: t(`shell.menu.${item.key}`), icon: item.icon, link: children[0]?.link, pages: children, active }
          })
          .filter((item) => item.pages.length),
      }))
      .filter((section) => section.items.length),
  )
}

export function useActions() {
  const { t } = useI18n()
  const access = useMe()
  return computed(() =>
    actions
      .map((section) => ({
        key: section.key,
        label: t(`shell.quick.${section.key}`),
        items: section.items
          .filter((item) => item.gate(access))
          .map((item) => ({ key: item.key, label: t(`shell.quick.${item.key}`), note: t(`shell.quick.${item.key}Note`), icon: item.icon, tone: item.tone, link: item.link })),
      }))
      .filter((section) => section.items.length),
  )
}

export function useAccount() {
  const { t } = useI18n()
  return computed(() => ({ key: 'account', label: t('shell.pages.account'), icon: pages.account.icon, link: pages.account.link }))
}

export function useCrumbs() {
  const { t } = useI18n()
  const page = usePage()
  const menu = useMenu()
  const params = useParams({ strict: false })
  return computed(() => {
    const current = page.value
    if (!current) return []
    const { skill = '', version = '', namespace = '' } = params.value
    const item = menu.value.flatMap((section) => section.items).find((entry) => entry.active)
    const label = t(`shell.pages.${current}`)
    if (!item) return [{ label }]
    const root = { label: item.label, link: item.link }
    if (current === 'skill') return [root, { label: skill }]
    if (current === 'namespace') return [root, { label: namespace }]
    if (current === 'version') return [root, { label: skill, link: linkOptions({ to: '/skills/$skill', params: { skill } }) }, { label: digest(version) }]
    if (item.pages.length > 1 || item.pages[0]?.key !== current) return [root, { label }]
    return [{ label }]
  })
}
