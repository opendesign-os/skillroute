import type { Screen } from './routes/_shell/-components'
import { createRouter } from '@tanstack/vue-router'
import { routeTree } from './routeTree.gen'

export const router = createRouter({
  routeTree,
  defaultPreload: 'intent',
  defaultOnCatch: (error) => console.error(error),
  scrollRestoration: true,
})

declare module '@tanstack/vue-router' {
  interface Register {
    router: typeof router
  }

  interface StaticDataRouteOption {
    page?: Screen
  }
}
