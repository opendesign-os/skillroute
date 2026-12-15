export type Tone = 'gray' | 'orange' | 'blue' | 'green' | 'red'

const action: Record<string, Tone> = {
  ingest: 'green',
  annotate: 'gray',
  approve: 'green',
  reject: 'red',
  certify: 'blue',
  channel: 'blue',
  yank: 'red',
  revoke: 'red',
  delete: 'red',
  visibility: 'blue',
  request: 'blue',
  status: 'orange',
  listed: 'gray',
  successor: 'orange',
  override: 'orange',
  bind: 'green',
  unbind: 'gray',
  grant: 'blue',
  policy: 'orange',
  derive: 'gray',
}

export const tones = {
  visibility: { public: 'blue', internal: 'orange', private: 'gray', requested: 'blue' },
  channel: { stable: 'blue', beta: 'orange' },
  role: { none: 'gray', read: 'gray', write: 'blue', admin: 'orange' },
  status: { active: 'green', deprecated: 'gray', unlisted: 'gray' },
  state: { draft: 'gray', review: 'orange', published: 'green', rejected: 'red', yanked: 'red', revoked: 'red' },
  verdict: { pass: 'green', warn: 'orange', fail: 'red', approved: 'green', rejected: 'red' },
  severity: { error: 'red', warning: 'orange' },
  choice: { route: 'green', ambiguous: 'orange', no_route: 'gray' },
  basis: { author: 'blue', rule: 'gray', model: 'orange' },
  mode: { manual: 'orange', auto: 'green' },
  scope: { self: 'blue', ancestor: 'gray', descendant: 'orange' },
  kind: { visibility: 'blue' },
  action,
} satisfies Record<string, Record<string, Tone>>

export type Kind = keyof typeof tones
