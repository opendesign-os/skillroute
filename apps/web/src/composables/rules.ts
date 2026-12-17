import type * as models from '@skillroute/models'
import { useI18n } from 'vue-i18n'
import { contains, short } from '../utils'
import { useDirectory } from './directory'

const cut = (value: string) => {
  const [kind = '', ...rest] = value.split(':')
  return [kind, rest.join(':')] as const
}

export const chosen = (rule: models.ingest.Rule) => cut(rule.principal)[0] === 'member'

export const specificity = (rule: models.ingest.Rule) => {
  const [kind, value] = cut(rule.target)
  if (kind === 'skill') return Number.MAX_SAFE_INTEGER
  if (kind === 'node') return value.split('/').length
  return 0
}

export const applies = (rule: models.ingest.Rule, path: string) => {
  const [kind, value] = cut(rule.target)
  if (kind === 'skill') return short(value) === short(path)
  return kind === 'node' && contains(value, path)
}

export const ordered = (rules: models.ingest.Rule[]) =>
  [...rules].sort((a, b) => specificity(b) - specificity(a) || a.target.localeCompare(b.target) || a.principal.localeCompare(b.principal))

export function useRules() {
  const { t } = useI18n()
  const { team } = useDirectory()
  const principal = (rule: models.ingest.Rule) => {
    const [kind, value] = cut(rule.principal)
    return kind === 'group' ? team(value) : t('availability.tenant')
  }
  const target = (rule: models.ingest.Rule) => {
    const [kind, value] = cut(rule.target)
    if (kind === 'source') return t('availability.source', { source: t(`source.${value}`) })
    if (kind === 'node') return t('availability.namespace', { path: value })
    return short(value)
  }
  const explain = (verdict: models.ingest.Verdict | undefined) => {
    if (!verdict) return ''
    if (verdict.choice) return t(verdict.on ? 'availability.opened' : 'availability.closed')
    if (verdict.rule) return `${principal(verdict.rule)} · ${target(verdict.rule)} → ${t(`tier.${verdict.rule.tier}`)}`
    return t('availability.fallback')
  }
  return { principal, target, explain }
}
