import { Link } from 'react-router-dom'
import { Calendar, MapPin } from 'lucide-react'
import type { Event } from '../types/api'
import { formatDate } from '../lib/utils'

export function EventCard({ event }: { event: Event }) {
  return (
    <Link
      to={`/events/${event.id}`}
      className="group overflow-hidden rounded-2xl border border-surface-600 bg-surface-800 transition hover:border-forge-500/50 hover:shadow-lg hover:shadow-forge-500/5"
    >
      <div className="relative aspect-[16/9] overflow-hidden bg-surface-700">
        {event.banner_url ? (
          <img
            src={event.banner_url}
            alt={event.title}
            className="h-full w-full object-cover transition group-hover:scale-105"
          />
        ) : (
          <div className="flex h-full items-center justify-center bg-gradient-to-br from-forge-900/40 to-surface-700">
            <Calendar className="h-12 w-12 text-forge-600/50" />
          </div>
        )}
        {event.category && (
          <span className="absolute left-3 top-3 rounded-full bg-surface-900/80 px-3 py-1 text-xs font-medium text-forge-400 backdrop-blur">
            {event.category.name}
          </span>
        )}
      </div>
      <div className="p-5">
        <h3 className="text-lg font-semibold text-white group-hover:text-forge-400 transition">
          {event.title}
        </h3>
        <p className="mt-2 line-clamp-2 text-sm text-gray-400">{event.description}</p>
        <div className="mt-4 flex flex-col gap-2 text-sm text-gray-500">
          <span className="flex items-center gap-2">
            <Calendar className="h-4 w-4 text-forge-500" />
            {formatDate(event.start_date)}
          </span>
          {event.venue && (
            <span className="flex items-center gap-2">
              <MapPin className="h-4 w-4 text-forge-500" />
              {event.venue.city}, {event.venue.country}
            </span>
          )}
        </div>
      </div>
    </Link>
  )
}
