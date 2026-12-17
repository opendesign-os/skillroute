// @ts-check
const disabled = process.env.OTEL_SDK_DISABLED?.trim().toLowerCase() === 'true'

const [traces, metrics, logs] = ['TRACES', 'METRICS', 'LOGS'].map((signal) => {
  if (disabled) return false
  const exporter = process.env[`OTEL_${signal}_EXPORTER`]?.trim() || 'otlp'
  if (exporter === 'none') return false
  if (exporter !== 'otlp') throw new Error(`OTEL_${signal}_EXPORTER must be otlp or none, got "${exporter}"`)
  return Boolean(process.env.OTEL_EXPORTER_OTLP_ENDPOINT?.trim() || process.env[`OTEL_EXPORTER_OTLP_${signal}_ENDPOINT`]?.trim())
})

if (traces || metrics || logs) {
  const { getNodeAutoInstrumentations } = await import('@opentelemetry/auto-instrumentations-node')
  const { NodeSDK } = await import('@opentelemetry/sdk-node')
  const { register } = await import('import-in-the-middle/register-hooks.mjs')
  process.env.OTEL_SERVICE_NAME ||= 'skillroute-login'
  register()
  const sdk = new NodeSDK({
    instrumentations: [getNodeAutoInstrumentations()],
    spanProcessors: traces ? undefined : [],
    metricReaders: metrics ? undefined : [],
    logRecordProcessors: logs ? undefined : [],
  })
  sdk.start()
  globalThis.telemetry = sdk
}
