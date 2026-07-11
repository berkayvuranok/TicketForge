import { useState, useEffect } from 'react'
import { useSearchParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { Search, SlidersHorizontal } from 'lucide-react'
import { eventApi } from '../api'
import { EventCard } from '../components/EventCard'
import { LoadingSpinner, EmptyState, SectionHeader } from '../components/ui'
import { Button } from '../components/ui'

const categoryFilters = [
  { slug: '', label: 'All' },
  { slug: 'music', label: 'Music' },
  { slug: 'arts', label: 'Cinema & Arts' },
  { slug: 'sports', label: 'Sports' },
  { slug: 'technology', label: 'Technology' },
]

export function EventsPage() {
  const [searchParams, setSearchParams] = useSearchParams()
  const [search, setSearch] = useState('')
  const [query, setQuery] = useState('')
  const category = searchParams.get('category') || ''

  useEffect(() => {
    const cat = searchParams.get('category')
    if (cat) setSearchParams({ category: cat }, { replace: true })
  }, [])

  const { data: categoriesData } = useQuery({
    queryKey: ['categories'],
    queryFn: () => eventApi.categories().then((r) => r.data),
  })

  const categories = categoriesData?.data || []
  const selectedCategory = categories.find((c) => c.slug === category)

  const { data, isLoading } = useQuery({
    queryKey: ['events', query, category],
    queryFn: () => {
      if (query) return eventApi.search(query).then((r) => r.data)
      const params: Record<string, string> = { limit: '20' }
      if (selectedCategory) params.category_id = selectedCategory.id
      return eventApi.list(params).then((r) => r.data)
    },
  })

  const events = data?.data || []

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault()
    setQuery(search)
  }

  const setCategory = (slug: string) => {
    if (slug) setSearchParams({ category: slug })
    else setSearchParams({})
  }

  return (
    <div className="mx-auto max-w-7xl px-4 py-10 sm:px-6">
      <SectionHeader
        title="Discover Events"
        subtitle="Concerts, cinema premieres, sports matches, and conferences"
      />

      <form onSubmit={handleSearch} className="mb-6 flex gap-3">
        <div className="relative flex-1">
          <Search className="absolute left-4 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-500" />
          <input
            type="text"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Search concerts, films, matches..."
            className="w-full rounded-xl border border-surface-600 bg-surface-800/80 py-3 pl-11 pr-4 text-white placeholder-gray-500 focus:border-forge-500 focus:outline-none focus:ring-1 focus:ring-forge-500/30"
          />
        </div>
        <Button type="submit">Search</Button>
      </form>

      <div className="mb-8 flex items-center gap-2 overflow-x-auto pb-2">
        <SlidersHorizontal className="h-4 w-4 shrink-0 text-gray-500" />
        {categoryFilters.map(({ slug, label }) => (
          <button
            key={slug || 'all'}
            type="button"
            onClick={() => setCategory(slug)}
            className={`shrink-0 rounded-full px-4 py-2 text-sm font-medium transition ${
              category === slug
                ? 'bg-forge-500 text-white'
                : 'border border-surface-600 text-gray-400 hover:border-forge-500/40 hover:text-white'
            }`}
          >
            {label}
          </button>
        ))}
      </div>

      {isLoading ? (
        <LoadingSpinner />
      ) : events.length === 0 ? (
        <EmptyState
          title="No events found"
          description={category ? `No published events in this category yet.` : 'Try a different search or browse all categories.'}
          action={
            category ? (
              <Button variant="outline" onClick={() => setCategory('')}>
                Show all events
              </Button>
            ) : undefined
          }
        />
      ) : (
        <>
          <p className="mb-6 text-sm text-gray-500">{events.length} event{events.length !== 1 ? 's' : ''} available</p>
          <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
            {events.map((event) => (
              <EventCard key={event.id} event={event} />
            ))}
          </div>
        </>
      )}
    </div>
  )
}
