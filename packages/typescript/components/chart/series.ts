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

export interface Tile {
  label: string
  value: string
  hint?: string
  detail?: string
  change?: Change
  parts?: Bar[]
}

export const palette = [1, 2, 3, 4, 5, 6].map((slot) => `var(--chart-${slot})`)
