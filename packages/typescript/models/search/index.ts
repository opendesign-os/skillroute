import { z } from 'zod'
import { Rule } from '../ingest'
import { Breakdown, UsageSearch } from './usage'

export * from './audits'
export * from './calls'
export * from './members'
export * from './overview'
export * from './requests'
export * from './roles'
export * from './usage'

export const Tier = Rule.shape.tier
export type Tier = z.infer<typeof Tier>

export const Power = z.enum(['all', 'on', 'off'])
export type Power = z.infer<typeof Power>

export const SkillsSearch = z.object({
  q: z.string().default('').catch(''),
  namespace: z.string().default('all').catch('all'),
  domain: z.string().default('all').catch('all'),
  tag: z.string().default('all').catch('all'),
  tier: Tier.or(z.literal('all')).default('all').catch('all'),
  tab: Power.default('all').catch('all'),
})

export const SkillTab = z.enum(['overview', 'versions', 'overrides', 'access', 'usage', 'history', 'settings'])
export type SkillTab = z.infer<typeof SkillTab>

export const SkillSearch = z.object({
  tab: SkillTab.default('overview').catch('overview'),
  span: UsageSearch.shape.span,
  entrypoint: UsageSearch.shape.entrypoint,
  by: Breakdown.default('harness').catch('harness'),
})

export const VersionSearch = z.object({
  file: z.string().default('').catch(''),
})

export const SourcesSearch = z.object({
  namespace: z.string().default('all').catch('all'),
})

export const ReviewTab = z.enum(['versions', 'visibility'])
export type ReviewTab = z.infer<typeof ReviewTab>

export const ReviewsSearch = z.object({
  tab: ReviewTab.default('versions').catch('versions'),
})

export const Symptom = z.enum(['silent', 'short', 'rivals', 'duplicates'])
export type Symptom = z.infer<typeof Symptom>

export const HealthSearch = z.object({
  tab: Symptom.default('silent').catch('silent'),
})

export const EvalsSearch = z.object({
  run: z.number().int().nonnegative().default(0).catch(0),
})

export const View = z.enum(['clusters', 'graph', 'tree', 'matrix'])
export type View = z.infer<typeof View>

export const Facet = z.enum(['domain', 'tag'])
export type Facet = z.infer<typeof Facet>

export const Heat = z.enum(['routed', 'skills'])
export type Heat = z.infer<typeof Heat>

export const Relation = z.enum(['requires', 'successor', 'duplicates', 'rivals'])
export type Relation = z.infer<typeof Relation>

export const AtlasSearch = z.object({
  view: View.default('clusters').catch('clusters'),
  facet: Facet.default('domain').catch('domain'),
  heat: Heat.default('routed').catch('routed'),
  q: z.string().default('').catch(''),
  focus: z.string().default('').catch(''),
  hidden: z.array(z.string()).default([]).catch([]),
  relations: z.array(Relation).default([...Relation.options]).catch([...Relation.options]),
  orphans: z.boolean().default(false).catch(false),
  rivals: z.boolean().default(false).catch(false),
})
