import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { ArrowRight, Sparkles } from 'lucide-react'
import { eventApi } from '../api'
import { EventCard } from '../components/EventCard'
import { LoadingSpinner } from '../components/ui'

export function HomePage() {
  const { data, isLoading } = useQuery({
    queryKey: ['events', 'featured'],
    queryFn: () => eventApi.list({ limit: '6' }).then((r) => r.data),
  })

  const events = data?.data || []

  return (
    <div>
      <section className="relative overflow-hidden border-b border-surface-600/50">
        <div className="absolute inset-0 bg-gradient-to-br from-forge-900/20 via-surface-900 to-surface-900" />
        <div className="absolute inset-0 bg-[radial-gradient(ellipse_at_top,_var(--tw-gradient-stops))] from-forge-500/10 via-transparent to-transparent" />
        <div className="relative mx-auto max-w-7xl px-4 py-24 sm:px-6 sm:py-32">
          <div className="max-w-2xl">
            <div className="mb-4 inline-flex items-center gap-2 rounded-full border border-forge-500/30 bg-forge-500/10 px-4 py-1.5 text-sm text-forge-400">
              <Sparkles className="h-4 w-4" />
              Enterprise Event Booking
            </div>
            <h1 className="text-4xl font-bold tracking-tight text-white sm:text-6xl">
              Forge unforgettable{' '}
              <span className="text-forge-500">experiences</span>
            </h1>
            <p className="mt-6 text-lg text-gray-400">
              Discover concerts, conferences, and live events. Book tickets instantly with secure payments and QR check-in.
            </p>
            <div className="mt-10 flex gap-4">
              <Link
                to="/events"
                className="inline-flex items-center gap-2 rounded-xl bg-forge-500 px-6 py-3 font-medium text-white hover:bg-forge-600 transition"
              >
                Browse Events
                <ArrowRight className="h-4 w-4" />
              </Link>
              <Link
                to="/register"
                className="inline-flex items-center rounded-xl border border-surface-500 px-6 py-3 font-medium text-gray-300 hover:bg-surface-700 transition"
              >
                Create Account
              </Link>
            </div>
          </div>
        </div>
      </section>

      <section className="mx-auto max-w-7xl px-4 py-16 sm:px-6">
        <div className="mb-8 flex items-center justify-between">
          <h2 className="text-2xl font-bold text-white">Featured Events</h2>
          <Link to="/events" className="text-sm text-forge-400 hover:text-forge-300">
            View all →
          </Link>
        </div>
        {isLoading ? (
          <LoadingSpinner />
        ) : events.length === 0 ? (
          <p className="text-center text-gray-500 py-12">No published events yet. Check back soon!</p>
        ) : (
          <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
            {events.map((event) => (
              <EventCard key={event.id} event={event} />
            ))}
          </div>
        )}
      </section>
    </div>
  )
}
