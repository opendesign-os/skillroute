import type { z } from 'zod'
import { encoder } from './encoder'
import { ingest } from './ingest'

export * from './core'
export * from './encoder'
export * from './ingest'

export const api = { ...ingest, ...encoder }

type Api = typeof api

export type Key = keyof Api
export type Input<K extends Key> = z.input<Api[K]['input']>
export type Output<K extends Key> = z.output<Api[K]['output']>
