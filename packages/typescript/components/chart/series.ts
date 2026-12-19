import type { Component, InjectionKey, MaybeRefOrGetter } from 'vue'
import { computed, toValue } from 'vue'
import { useI18n } from 'vue-i18n'

export interface Series {
  key: string
  label: string
  color: string
  mark: 'bar' | 'line' | 'area'
  values: Array<number | null>
}

export interface Bar {
  label: string
  value: number | null
  detail?: string
  color?: string
}

export interface Change {
  text: string
  direction: 'up' | 'down' | 'flat'
  tone: 'good' | 'bad' | 'neutral'
}

export const ratio = (part: number, whole: number) => (whole ? part / whole : 0)

export const rollup = (parts: Bar[], label: string, size = 5): Bar[] => {
  const ranked = parts.filter((part) => part.value && part.label !== label).sort((first, second) => (second.value ?? 0) - (first.value ?? 0))
  const rest = [...ranked.slice(size), ...parts.filter((part) => part.label === label)].reduce((sum, part) => sum + (part.value ?? 0), 0)
  return rest ? [...ranked.slice(0, size), { label, value: rest, color: 'var(--chart-muted)' }] : ranked
}

export function useParts(parts: MaybeRefOrGetter<Bar[]>) {
  const { n } = useI18n()
  const total = computed(() => toValue(parts).reduce((sum, part) => sum + (part.value ?? 0), 0))
  const amount = (part: Bar) => part.detail ?? n(part.value ?? 0, 'integer')
  const share = (part?: Bar) => (total.value ? n((part?.value ?? 0) / total.value, 'percent') : '—')
  return { total, amount, share }
}

export function useChange() {
  const { n } = useI18n()
  return (current: number, before: number, rate = false): Change => {
    const delta = current - before
    const text = rate ? n(delta, 'delta') : before ? n(delta / before, 'delta') : n(delta, 'signed')
    return { text, direction: delta > 0 ? 'up' : delta < 0 ? 'down' : 'flat', tone: delta > 0 ? 'good' : delta < 0 ? 'bad' : 'neutral' }
  }
}

export interface Tile {
  label: string
  value?: string
  icon?: Component
  hint?: string
  detail?: string
  change?: Change
  parts?: Bar[]
  trend?: number[]
  mark?: 'line' | 'area' | 'dots' | 'tally' | 'gauge' | 'columns'
  link?: object
  color?: string
}

export const anchor: InjectionKey<Component> = Symbol('anchor')

export const palette = [1, 2, 3, 4, 5, 6].map((slot) => `var(--chart-${slot})`)

export const hours = (items: Array<{ at: string; count: number }>) => {
  const values = Array.from({ length: 7 }, () => Array.from({ length: 24 }, () => 0))
  for (const item of items) {
    const date = new Date(item.at)
    values[(date.getDay() + 6) % 7]![date.getHours()]! += item.count
  }
  return values
}

export const days = (items: Array<{ at: string; count: number }>) => {
  const start = (value: Date) => {
    const day = new Date(value.getFullYear(), value.getMonth(), value.getDate())
    day.setDate(day.getDate() - ((day.getDay() + 6) % 7))
    return day
  }
  if (!items.length) return { values: Array.from({ length: 7 }, () => [] as number[]), weeks: [] as Date[] }
  const dates = items.map((item) => new Date(item.at))
  const first = start(new Date(Math.min(...dates.map((date) => date.getTime()))))
  const columns = Math.max(1, Math.ceil((Math.max(...dates.map((date) => date.getTime())) - first.getTime() + 1) / (7 * 86_400_000)))
  const values = Array.from({ length: 7 }, () => Array.from({ length: columns }, () => 0))
  for (const [index, item] of items.entries()) {
    const date = dates[index]!
    const column = Math.floor((start(date).getTime() - first.getTime()) / (7 * 86_400_000))
    values[(date.getDay() + 6) % 7]![column]! += item.count
  }
  return { values, weeks: Array.from({ length: columns }, (_, index) => new Date(first.getTime() + index * 7 * 86_400_000)) }
}
