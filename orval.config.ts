import type { InputFiltersOptions, Options } from 'orval'
import { defineConfig, defineTransformer } from 'orval'

const writable = defineTransformer((spec) => {
  const schemas = spec.components?.schemas ?? {}
  for (const item of Object.values(spec.paths ?? {})) {
    for (const operation of Object.values(item ?? {})) {
      const media = typeof operation === 'object' && operation && 'requestBody' in operation ? operation.requestBody?.content?.['application/json'] : undefined
      const name = media?.schema?.$ref?.split('/').pop()
      const schema = name ? schemas[name] : undefined
      const properties = Object.entries(schema?.properties ?? {}).filter(([, property]) => !property.readOnly)
      if (!media || !schema || properties.length === Object.keys(schema.properties ?? {}).length) continue
      const kept = Object.fromEntries(properties)
      media.schema = { ...schema, properties: kept, required: schema.required?.filter((key: string) => key in kept) }
    }
  }
  return spec
})

const service = (name: string, filters: InputFiltersOptions, baseUrl?: string): Options => ({
  input: { target: `services/${name}/docs/openapi.json`, filters, override: { transformer: writable } },
  output: {
    target: `packages/typescript/queries/${name}/index.ts`,
    schemas: { path: `packages/typescript/models/${name}`, type: 'zod', mode: 'single', importPath: `@skillroute/models/${name}` },
    schemaFileExtension: '.ts',
    client: 'vue-query',
    baseUrl,
    packageJson: 'packages/typescript/queries/package.json',
    clean: true,
    override: { mutator: { path: 'packages/typescript/queries/client/fetch.ts', name: 'send' }, fetch: { includeHttpResponseReturnType: false, forceSuccessResponse: true } },
  },
})

export default defineConfig({
  ingest: service('ingest', { mode: 'exclude', operationIds: ['push', 'erase-blob'] }),
  encoder: service('encoder', { mode: 'include', operationIds: ['health'] }, '/encoder'),
  router: service('router', { mode: 'include', operationIds: ['create-trace', 'get-stats', 'list-evals', 'get-eval', 'read-file', 'list-calls', 'list-call-facets', 'export-calls', 'get-usage', 'list-events'] }, '/router'),
})
