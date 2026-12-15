import type { Relation } from '@skillroute/models'
import type { Listing } from '@skillroute/models/ingest'
import type { Pair } from '@skillroute/models/router'
import { GraphLayoutType } from '@unovis/ts'
import { short } from './display'

export interface Dot {
  id: string
  label: string
  group: string
  color: string
  size: number
  heat: number
  dim: boolean
}

export interface Line {
  source: string
  target: string
  kind: Relation
  color: string
}

export interface Leaf {
  id: string
  label: string
  color: string
}

export interface Branch {
  key: string
  label: string
  color: string
  items: Leaf[]
}

export interface Group {
  key: string
  label: string
  color: string
  count: number
}

export const swatches = Array.from({ length: 13 }, (_, index) => `var(--swatch-${index + 1})`)

export const hues: Record<Relation, string> = {
  requires: 'var(--relation-requires)',
  successor: 'var(--relation-successor)',
  duplicates: 'var(--relation-duplicates)',
  rivals: 'var(--relation-rivals)',
}

export const other = '*'

const kinds: Record<Pair['kind'], Relation> = { requires: 'requires', successor: 'successor', duplicate: 'duplicates', rival: 'rivals' }

export function relations(pairs: Pair[], known: Set<string>): Line[] {
  return pairs.flatMap((pair) => {
    const source = short(pair.source)
    const target = short(pair.target)
    if (!known.has(source) || !known.has(target)) return []
    const kind = kinds[pair.kind]
    return [{ source, target, kind, color: hues[kind] }]
  })
}

export function ranking(skills: Listing[]) {
  const counts = new Map<string, number>()
  for (const skill of skills) for (const tag of skill.tags) counts.set(tag, (counts.get(tag) ?? 0) + 1)
  return [...counts.entries()].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
}

export interface Point {
  x: number
  y: number
}

export const mix = (color: string, weight: number, base: string) => `color-mix(in oklab, ${color} ${Math.round(weight * 100)}%, ${base})`

export const tip = '[&_.justify-between]:gap-5'

export const preset = {
  layoutType: GraphLayoutType.Precalculated,
  layoutAutofit: false,
  disableDrag: true,
  disableBrush: true,
  linkHighlightOnHover: false,
  nodeStrokeWidth: 1.2,
  nodeEnterScale: 0,
  nodeExitScale: 0,
}

export function spheres(id: string, colors: string[]) {
  const unique = [...new Set(colors)]
  const stop = (offset: number, color: string) => `<stop offset="${offset}%" style="stop-color:${color}"/>`
  const gradients = unique.map(
    (color, index) => `<radialGradient id="${id}-${index}" cx="36%" cy="30%" r="78%">${stop(0, mix(color, 0.4, 'white'))}${stop(45, color)}${stop(100, mix(color, 0.6, 'black'))}</radialGradient>`,
  )
  return {
    defs: `<filter id="glow" x="-100%" y="-100%" width="300%" height="300%"><feGaussianBlur stdDeviation="3" result="blur"/><feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge></filter>${gradients.join('')}`,
    fill: (color: string) => `url(#${id}-${unique.indexOf(color)})`,
  }
}

export const stops = Array.from({ length: 5 }, (_, index) => `var(--ramp-${index + 1})`)

export function ramp(value: number) {
  const scaled = Math.min(1, Math.max(0, value)) * (stops.length - 1)
  const index = Math.min(stops.length - 2, Math.floor(scaled))
  return mix(stops[index]!, 1 - (scaled - index), stops[index + 1]!)
}

export function radial(groups: Array<{ key: string; members: string[] }>) {
  const total = groups.reduce((sum, group) => sum + Math.max(group.members.length, 2), 0)
  const centers = new Map<string, Point>()
  const points = new Map<string, Point>()
  let angle = -Math.PI / 2
  for (const group of groups) {
    const span = (Math.PI * 2 * Math.max(group.members.length, 2)) / total
    const middle = angle + span / 2
    centers.set(group.key, { x: Math.cos(middle) * 36, y: Math.sin(middle) * 36 })
    group.members.forEach((member, index) => {
      const share = (index + 0.5) / group.members.length
      const turn = middle - span * 0.42 + share * span * 0.84
      const reach = 70 + ((index % 3) - 1) * 9
      points.set(member, { x: Math.cos(turn) * reach, y: Math.sin(turn) * reach })
    })
    angle += span
  }
  return { centers, points }
}
