import type { InputFiltersOptions, Options } from 'orval'
import { defineConfig } from 'orval'

const service = (name: string, filters: InputFiltersOptions, baseUrl?: string): Options => ({
  input: { target: `services/${name}/docs/openapi.json`, filters },
  output: {
    target: `packages/typescript/queries/${name}/index.ts`,
    schemas: { path: `packages/typescript/models/${name}`, type: 'zod', mode: 'single', importPath: `@skillroute/models/${name}` },
    schemaFileExtension: '.ts',
    client: 'vue-query',
    baseUrl,
    packageJson: 'packages/typescript/queries/package.json',
    clean: true,
    override: { mutator: { path: 'packages/typescript/queries/client/fetch.ts', name: 'request' }, fetch: { includeHttpResponseReturnType: false, forceSuccessResponse: true } },
  },
})

export default defineConfig({
  ingest: service('ingest', { mode: 'exclude', operationIds: ['push'] }),
  encoder: service('encoder', { mode: 'include', operationIds: ['health'] }, '/encoder'),
  router: service('router', { mode: 'include', operationIds: ['create-trace', 'get-stats', 'list-evals', 'get-eval', 'read-file'] }, '/router'),
})
