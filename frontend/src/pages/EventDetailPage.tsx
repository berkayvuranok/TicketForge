import { useParams } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { Calendar, MapPin, Users } from 'lucide-react'
import { eventApi } from '../api'
import { LoadingSpinner } from '../components/ui'
import { formatDate } from '../lib/utils'

export function EventDetailPage() {
  const { id } = useParams<{ id: string }>()

  const { data, isLoading, error } = useQuery({
    queryKey: ['event', id],
    queryFn: () => eventApi.getById(id!).then((r) => r.data),
    enabled: !!id,
  })

  const event = data?.data

  if (isLoading) return <LoadingSpinner />
  if (error || !event) {
    return (
      <div className="mx-auto max-w-7xl px-4 py-16 text-center">
        <p className="text-gray-400">Event not found</p>
      </div>
    )
  }

  return (
    <div className="mx-auto max-w-4xl px-4 py-10 sm:px-6">
      <div className="overflow-hidden rounded-2xl border border-surface-600 bg-surface-800">
        <div className="aspect-[21/9] bg-surface-700">
          {event.banner_url ? (
            <img src={event.banner_url} alt={event.title} className="h-full w-full object-cover" />
          ) : (
            <div className="flex h-full items-center justify-center bg-gradient-to-br from-forge-900/30 to-surface-700">
              <Calendar className="h-16 w-16 text-forge-600/40" />
            </div>
          )}
        </div>
        <div className="p-8">
          {event.category && (
            <span className="inline-block rounded-full bg-forge-500/10 px-3 py-1 text-sm text-forge-400 mb-4">
              {event.category.name}
            </span>
          )}
          <h1 className="text-3xl font-bold text-white">{event.title}</h1>
          <div className="mt-6 flex flex-wrap gap-6 text-sm text-gray-400">
            <span className="flex items-center gap-2">
              <Calendar className="h-4 w-4 text-forge-500" />
              {formatDate(event.start_date)}
            </span>
            {event.venue && (
              <span className="flex items-center gap-2">
                <MapPin className="h-4 w-4 text-forge-500" />
                {event.venue.name}, {event.venue.city}
              </span>
            )}
            <span className="flex items-center gap-2">
              <Users className="h-4 w-4 text-forge-500" />
              Capacity: {event.capacity}
            </span>
          </div>
          <div className="mt-8 prose prose-invert max-w-none">
            <p className="text-gray-300 leading-relaxed whitespace-pre-wrap">{event.description}</p>
          </div>
          <div className="mt-8 rounded-xl border border-surface-600 bg-surface-700/50 p-6">
            <p className="text-sm text-gray-400">
              Ticket booking is available for published events with ticket types configured.
              Sign in to reserve seats and complete your purchase.
            </p>
            <span className="mt-2 inline-block rounded-lg bg-surface-600 px-3 py-1 text-xs font-medium uppercase tracking-wide text-gray-400">
              {event.status}
            </span>
          </div>
        </div>
      </div>
    </div>
  )
}
