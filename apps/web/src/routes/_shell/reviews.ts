import { ReviewsSearch } from '@skillroute/models'
import { createFileRoute, stripSearchParams } from '@tanstack/vue-router'

export const Route = createFileRoute('/_shell/reviews')({
  validateSearch: ReviewsSearch,
  search: { middlewares: [stripSearchParams(ReviewsSearch.parse({}))] },
  staticData: { area: 'review', page: 'reviews', role: 'reviewer' },
})
