import type { Grant } from '@skillroute/models/ingest'
import { useStorage } from '@vueuse/core'

export type Area = 'library' | 'review' | 'governance' | 'admin'

export type Screen = 'overview' | 'skills' | 'atlas' | 'skill' | 'version' | 'sources' | 'upload' | 'reviews' | 'health' | 'debug' | 'evals' | 'namespaces' | 'namespace' | 'ops'

export const personas = ['read', 'write', 'admin', 'reviewer', 'platform', 'personal'] as const

export type Persona = (typeof personas)[number]

const browse: Screen[] = ['overview', 'skills', 'atlas', 'skill', 'version', 'debug']

const screens: Record<Persona, Screen[]> = {
  read: browse,
  write: [...browse, 'sources', 'upload', 'health'],
  admin: [...browse, 'sources', 'upload', 'health', 'reviews', 'namespaces', 'namespace'],
  reviewer: [...browse, 'reviews'],
  platform: [...browse, 'sources', 'upload', 'health', 'reviews', 'evals', 'namespaces', 'namespace', 'ops'],
  personal: [...browse, 'upload', 'health', 'evals', 'ops'],
}

const roles: Record<Persona, Grant['role']> = { read: 'read', write: 'write', admin: 'admin', reviewer: 'read', platform: 'admin', personal: 'admin' }

export const persona = useStorage<Persona>('skillroute.persona', 'platform')

export const allowed = (screen: Screen) => screens[persona.value].includes(screen)

export const role = () => roles[persona.value]

export const reviewable = (visibility: string) => persona.value !== 'reviewer' || visibility === 'public'
