export interface Series {
  key: string
  label: string
  color: string
  mark: 'bar' | 'line' | 'area'
  values: Array<number | null>
}

export interface Bar {
  id?: string
  label: string
  value: number | null
  detail?: string
  color?: string
  change?: Change
}

export interface Trend {
  series: Series
  titles: string[]
  format: (value: number) => string
  partial?: boolean
  labels?: [string, string]
}

export interface Change {
  text: string
  direction: 'up' | 'down' | 'flat'
  tone: 'good' | 'bad' | 'neutral'
}

export interface Scale {
  value: number
  total: number
  labels: [string, string]
  color?: string
}

export interface Tile {
  label: string
  value: string
  hint?: string
  detail?: string
  change?: Change
  trend?: Trend
  ratio?: number | null
  parts?: Bar[]
  ticks?: Scale
  quota?: Scale
  gauge?: Gauge
}

export interface Gauge {
  value: number
}

export const palette = [1, 2, 3, 4, 5, 6].map((slot) => `var(--chart-${slot})`)

export const ramp = [1, 2, 3, 4, 5].map((step) => `var(--ramp-${step})`)

export const muted = 'var(--chart-muted)'

export const ends = (labels: string[]): [string, string] => [labels[0] ?? '', labels.at(-1) ?? '']
