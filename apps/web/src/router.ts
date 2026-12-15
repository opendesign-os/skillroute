import type { Area, Role, Screen } from './composables'
import { createRouter } from '@tanstack/vue-router'
import { routeTree } from './routeTree.gen'

export const router = createRouter({
  routeTree,
  defaultPreload: 'intent',
  scrollRestoration: true,
})

declare module '@tanstack/vue-router' {
  interface Register {
    router: typeof router
  }

  interface StaticDataRouteOption {
    area?: Area
    page?: Screen
    role?: Role
  }
}
