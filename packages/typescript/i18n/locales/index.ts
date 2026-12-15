import { enUS } from './en-US'
import { zhCN } from './zh-CN'

export type { Messages } from './zh-CN'

export const messages = { 'zh-CN': zhCN, 'en-US': enUS }

export type Language = keyof typeof messages

export const languages: Array<{ value: Language; label: string }> = [
  { value: 'zh-CN', label: '简体中文' },
  { value: 'en-US', label: 'English' },
]
