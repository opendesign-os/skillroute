import { setTimeout } from 'node:timers/promises'

declare global {
  var telemetry: { shutdown: () => Promise<void> } | undefined
}

export default defineNitroPlugin((nitroApp) => {
  nitroApp.hooks.hook('close', () => Promise.race([globalThis.telemetry?.shutdown(), setTimeout(10_000)]))
})
