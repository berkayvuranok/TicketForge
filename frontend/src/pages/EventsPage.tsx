import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { Search } from 'lucide-react'
import { eventApi } from '../api'
import { EventCard } from '../components/EventCard'
import { LoadingSpinner, EmptyState } from '../components/ui'

export function EventsPage() {
  const [search, setSearch] = useState('')
  const [query, setQuery] = useState('')

  const { data, isLoading } = useQuery({
    queryKey: ['events', query],
    queryFn: () =>
      query
        ? eventApi.search(query).then((r) => r.data)
        : eventApi.list().then((r) => r.data),
  })

  const events = data?.data || []

  const handleSearch = (e: React.FormEvent) => {
    e.preventDefault()
    setQuery(search)
  }

  return (
    <div className="mx-auto max-w-7xl px-4 py-10 sm:px-6">
      <div className="mb-8">
        <h1 className="text-3xl font-bold text-white">Events</h1>
        <p className="mt-2 text-gray-400">Discover and book amazing live experiences</p>
      </div>

      <form onSubmit={handleSearch} className="mb-8 flex gap-3">
        <div className="relative flex-1">
          <Search className="absolute left-4 top-1/2 h-4 w-4 -translate-y-1/2 text-gray-500" />
          <input
            type="text"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Search events..."
            className="w-full rounded-xl border border-surface-600 bg-surface-800 py-3 pl-11 pr-4 text-white placeholder-gray-500 focus:border-forge-500 focus:outline-none"
          />
        </div>
        <button
          type="submit"
          className="rounded-xl bg-forge-500 px-6 py-3 font-medium text-white hover:bg-forge-600 transition"
        >
          Search
        </button>
      </form>

      {isLoading ? (
        <LoadingSpinner />
      ) : events.length === 0 ? (
        <EmptyState title="No events found" description="Try a different search or check back later." />
      ) : (
        <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
          {events.map((event) => (
            <EventCard key={event.id} event={event} />
          ))}
        </div>
      )}
    </div>
  )
}
