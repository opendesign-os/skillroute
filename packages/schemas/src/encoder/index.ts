import type { Endpoint } from '../core'
import { EncoderHealth, Visibility } from '@skillroute/models'
import { z } from 'zod'
import { Exposure } from '../core'

export const Entry = z.object({
  version: z.string(),
  name: z.string(),
  description: z.string(),
  body: z.string(),
  questions: z.array(z.string()).optional(),
  visibility: Visibility,
  os: z.array(z.string()).optional(),
  commands: z.array(z.string()).optional(),
})
export type Entry = z.infer<typeof Entry>

export const Encoding = z.object({
  model: z.string(),
})
export type Encoding = z.infer<typeof Encoding>

export const Filter = z.object({
  user: z.string().optional(),
  orgs: z.array(z.string()).optional(),
  prefixes: z.array(z.string()).optional(),
  os: z.string().optional(),
  commands: z.array(z.string()).nullish(),
})
export type Filter = z.infer<typeof Filter>

export const Query = z.object({
  text: z.string(),
  limit: z.int().min(1).max(1000).optional(),
  filter: Filter.optional(),
  model: z.string().nullish(),
})
export type Query = z.infer<typeof Query>

export const Result = z.object({
  uri: z.string(),
  score: z.number(),
  question: z.string().nullable(),
})
export type Result = z.infer<typeof Result>

export const Results = z.object({
  model: z.string(),
  results: z.array(Result),
})
export type Results = z.infer<typeof Results>

export const Draft = z.object({
  uri: z.string(),
  name: z.string(),
  description: z.string(),
  body: z.string(),
  limit: z.int().min(1).max(100).optional(),
  model: z.string().nullish(),
})
export type Draft = z.infer<typeof Draft>

export const Duplicate = z.object({
  uri: z.string(),
  similarity: z.number(),
})
export type Duplicate = z.infer<typeof Duplicate>

export const Duplicates = z.object({
  model: z.string(),
  duplicates: z.array(Duplicate),
})
export type Duplicates = z.infer<typeof Duplicates>

export const Comparison = z.object({
  text: z.string(),
  uris: z.array(z.string()),
  model: z.string().nullish(),
})
export type Comparison = z.infer<typeof Comparison>

export const Similarity = z.object({
  model: z.string(),
  overlap: z.array(z.array(z.number())),
})
export type Similarity = z.infer<typeof Similarity>

const none = z.void()
const skill = z.object({ skill: z.string() })

export const encoder = {
  'encoder.health': { service: 'encoder', method: 'GET', path: '/health', input: none, output: EncoderHealth },
  'encoder.search': {
    service: 'encoder',
    method: 'POST',
    path: '/search',
    input: Query,
    output: Results,
    body: 'json',
  },
  'encoder.duplicates': {
    service: 'encoder',
    method: 'POST',
    path: '/duplicates',
    input: Draft,
    output: Duplicates,
    body: 'json',
  },
  'encoder.similarity': {
    service: 'encoder',
    method: 'POST',
    path: '/similarity',
    input: Comparison,
    output: Similarity,
    body: 'json',
  },
  'encoder.encode': {
    service: 'encoder',
    method: 'PUT',
    path: '/skills/:skill',
    input: skill.extend(Entry.shape),
    output: Encoding,
    body: 'json',
  },
  'encoder.visibility': {
    service: 'encoder',
    method: 'PATCH',
    path: '/skills/:skill',
    input: skill.extend(Exposure.shape),
    output: none,
    body: 'json',
  },
  'encoder.delete': { service: 'encoder', method: 'DELETE', path: '/skills/:skill', input: skill, output: none },
} as const satisfies Record<string, Endpoint>
