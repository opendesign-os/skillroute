export type Tone = 'gray' | 'orange' | 'blue' | 'green' | 'red'

export const tones = {
  visibility: { public: 'blue', internal: 'orange', private: 'gray', requested: 'blue' },
  channel: { stable: 'blue', beta: 'orange' },
  status: {
    active: 'green',
    deprecated: 'gray',
    unlisted: 'gray',
    invited: 'orange',
    inactive: 'gray',
    archived: 'gray',
    pending: 'orange',
    approved: 'green',
    rejected: 'red',
    cancelled: 'gray',
    expired: 'gray',
    revoked: 'red',
  },
  state: { draft: 'gray', review: 'orange', published: 'green', rejected: 'red', yanked: 'red', revoked: 'red' },
  verdict: { pass: 'green', warn: 'orange', fail: 'red', approved: 'green', rejected: 'red' },
  severity: { error: 'red', warning: 'orange' },
  tier: { required: 'blue', enabled: 'green', optional: 'gray', blocked: 'red' },
  outcome: { ok: 'green', not_found: 'gray', forbidden: 'red', error: 'red', success: 'green', denied: 'red' },
  effect: { allow: 'green', deny: 'red' },
  level: { system: 'red', tenant: 'blue', user: 'gray' },
  principal: { member: 'gray', group: 'blue', key: 'orange', node: 'gray', system: 'gray' },
  source: { public: 'blue', shared: 'orange', tenant: 'gray', personal: 'gray', router: 'gray', edge: 'orange' },
  entrypoint: { mcp: 'blue', web: 'gray', api: 'orange' },
  method: { route: 'blue', list: 'gray', get: 'gray', read: 'green', feedback: 'orange', gap: 'red' },
  choice: { route: 'green', ambiguous: 'orange', no_route: 'gray' },
  basis: { author: 'blue', rule: 'gray', model: 'orange' },
  mode: { manual: 'orange', auto: 'green' },
  kind: { visibility: 'blue' },
} satisfies Record<string, Record<string, Tone>>

export type Kind = keyof typeof tones
