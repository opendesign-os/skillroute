const numbers = {
  integer: { maximumFractionDigits: 0 },
  decimal: { maximumFractionDigits: 2 },
  compact: { notation: 'compact', maximumFractionDigits: 1 },
  percent: { style: 'percent', maximumFractionDigits: 0 },
  precise: { style: 'percent', maximumFractionDigits: 1 },
  delta: { style: 'percent', maximumFractionDigits: 1, signDisplay: 'exceptZero' },
  signed: { signDisplay: 'exceptZero', maximumFractionDigits: 3 },
} as const

const dates = {
  date: { year: 'numeric', month: 'short', day: 'numeric' },
  day: { month: 'short', day: 'numeric' },
  time: { month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit', hour12: false },
  clock: { hour: '2-digit', minute: '2-digit', hour12: false },
  weekday: { weekday: 'short' },
} as const

export const numberFormats = { 'zh-CN': numbers, 'en-US': numbers }

export const datetimeFormats = { 'zh-CN': dates, 'en-US': dates }
