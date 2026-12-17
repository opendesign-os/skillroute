import * as models from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/reviews')({
  validateSearch: models.ReviewsSearch,
  search: { middlewares: [stripSearchParams(models.ReviewsSearch.parse({}))] },
  staticData: { area: 'review', page: 'reviews' },
})
