import type { Component, InjectionKey } from 'vue'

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
  change?: Change
}

export interface Change {
  text: string
  direction: 'up' | 'down' | 'flat'
  tone: 'good' | 'bad' | 'neutral'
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
