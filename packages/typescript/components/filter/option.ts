export interface Option<T extends string = string> {
  value: T
  label: string
  detail?: string
  depth?: number
  group?: string
  disabled?: boolean
}
