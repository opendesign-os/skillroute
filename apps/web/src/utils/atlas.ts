import type { Relation } from '@skillroute/models'
import type { Listing } from '@skillroute/models/ingest'
import { short } from './display'
import { diagnoses, effectiveOf, find, skills, usageOf } from './samples'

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

export const palette = ['#f9a8d4', '#c4b5fd', '#67e8f9', '#86efac', '#fcd34d', '#a5b4fc', '#fda4af', '#5eead4', '#f0abfc', '#93c5fd', '#bef264', '#fdba74', '#cbd5e1']

export const hues: Record<Relation, string> = {
  requires: '#06b6d4',
  successor: '#f59e0b',
  duplicates: '#ec4899',
  rivals: '#f97316',
}

export const other = '*'

export function relations(): Line[] {
  const known = (uri: string) => !!find(uri)
  return [
    ...skills.flatMap((skill) =>
      effectiveOf(skill.uri)
        .requires.filter(known)
        .map((target) => ({ source: short(skill.uri), target: short(target), kind: 'requires' as const, color: hues.requires })),
    ),
    ...skills.flatMap((skill) => (skill.successor && known(skill.successor) ? [{ source: short(skill.uri), target: short(skill.successor), kind: 'successor' as const, color: hues.successor }] : [])),
    ...diagnoses.flatMap((item) =>
      (item.symptom === 'duplicates' || item.symptom === 'rivals') && known(item.uri) && known(item.other)
        ? [{ source: short(item.uri), target: short(item.other), kind: item.symptom, color: hues[item.symptom] }]
        : [],
    ),
  ]
}

export function ranking() {
  const counts = new Map<string, number>()
  for (const skill of skills) for (const tag of skill.tags) counts.set(tag, (counts.get(tag) ?? 0) + 1)
  return [...counts.entries()].sort((a, b) => b[1] - a[1] || a[0].localeCompare(b[0]))
}

export const heat = (skill: Listing) => usageOf(skill.uri).routed

export interface Point {
  x: number
  y: number
}

const channels = (hex: string) => [1, 3, 5].map((index) => Number.parseInt(hex.slice(index, index + 2), 16))

export const alpha = (hex: string, value: number) => `rgba(${channels(hex).join(',')},${value})`

export function tint(hex: string, amount: number) {
  const target = amount > 0 ? 255 : 0
  const mixed = channels(hex).map((channel) => Math.round(channel + (target - channel) * Math.abs(amount)))
  return `#${mixed.map((channel) => channel.toString(16).padStart(2, '0')).join('')}`
}

export const tip = '[&_.justify-between]:gap-5'

export const sphere = (color: string) => `url(#sphere-${color.slice(1)})`

export function defs(colors: string[]) {
  const gradients = [...new Set(colors)].map(
    (color) =>
      `<radialGradient id="sphere-${color.slice(1)}" cx="36%" cy="30%" r="78%"><stop offset="0%" stop-color="${tint(color, 0.6)}"/><stop offset="45%" stop-color="${color}"/><stop offset="100%" stop-color="${tint(color, -0.4)}"/></radialGradient>`,
  )
  return `<filter id="glow" x="-100%" y="-100%" width="300%" height="300%"><feGaussianBlur stdDeviation="3" result="blur"/><feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge></filter>${gradients.join('')}`
}

export const stops = ['#ecfeff', '#a5f3fc', '#22d3ee', '#0891b2', '#155e75']

export function ramp(value: number) {
  const scaled = Math.min(1, Math.max(0, value)) * (stops.length - 1)
  const index = Math.min(stops.length - 2, Math.floor(scaled))
  const to = channels(stops[index + 1]!)
  const mixed = channels(stops[index]!).map((channel, at) => Math.round(channel + (to[at]! - channel) * (scaled - index)))
  return `#${mixed.map((channel) => channel.toString(16).padStart(2, '0')).join('')}`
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
