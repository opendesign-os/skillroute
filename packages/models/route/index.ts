import { z } from 'zod'

export const Choice = z.enum(['route', 'ambiguous', 'no_route'])
export type Choice = z.infer<typeof Choice>

export const Path = z.enum(['lexicon', 'grams', 'dense'])
export type Path = z.infer<typeof Path>

export const Context = z.object({
  languages: z.array(z.string()),
  os: z.string(),
  commands: z.array(z.string()),
  harness: z.string(),
  active: z.array(z.string()),
  explicit: z.array(z.string()),
  interactive: z.boolean(),
  local: z.boolean(),
})
export type Context = z.infer<typeof Context>

export const Candidate = z.object({
  uri: z.string(),
  version: z.string(),
  ranks: z.record(Path, z.int().nullable()),
  fused: z.number(),
  score: z.number().nullable(),
  p: z.number().min(0).max(1),
  requires: z.array(z.string()),
  reasons: z.array(z.string()),
  evidence: z.array(z.string()),
})
export type Candidate = z.infer<typeof Candidate>

export const Routing = z.object({
  decision: Choice,
  skills: z.array(Candidate),
  questions: z.array(z.string()),
  trace: z.string(),
  timings: z.record(z.string(), z.number()),
  fallback: z.string().nullable(),
})
export type Routing = z.infer<typeof Routing>
