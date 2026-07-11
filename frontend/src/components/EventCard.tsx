import { Link } from 'react-router-dom'
import { Calendar, MapPin, Ticket } from 'lucide-react'
import type { Event } from '../types/api'
import { formatDate, formatPrice, Badge } from '../components/ui'

export function EventCard({ event, featured = false }: { event: Event; featured?: boolean }) {
  const available = event.ticket_types?.reduce((sum, t) => sum + t.available_quantity, 0) ?? 0

  return (
    <Link
      to={`/events/${event.id}`}
      className={`group card-hover overflow-hidden rounded-2xl border border-surface-600/80 bg-surface-800/80 ${featured ? 'lg:flex lg:flex-row' : ''}`}
    >
      <div className={`relative overflow-hidden bg-surface-700 ${featured ? 'lg:w-2/5 lg:aspect-auto lg:min-h-[220px]' : 'aspect-[16/10]'}`}>
        {event.banner_url ? (
          <img
            src={event.banner_url}
            alt={event.title}
            className="h-full w-full object-cover transition duration-500 group-hover:scale-105"
            loading="lazy"
          />
        ) : (
          <div className="flex h-full min-h-[180px] items-center justify-center bg-gradient-to-br from-forge-900/50 to-surface-700">
            <Ticket className="h-12 w-12 text-forge-600/40" />
          </div>
        )}
        <div className="absolute inset-0 bg-gradient-to-t from-surface-900/80 via-transparent to-transparent" />
        {event.category && (
          <Badge className="absolute left-3 top-3 border border-white/10 bg-surface-900/80 text-forge-300 backdrop-blur">
            {event.category.name}
          </Badge>
        )}
        {event.price_from != null && (
          <div className="absolute bottom-3 right-3 rounded-lg bg-forge-500 px-3 py-1.5 text-sm font-bold text-white shadow-lg">
            From {formatPrice(event.price_from)}
          </div>
        )}
      </div>

      <div className={`p-5 ${featured ? 'lg:flex lg:flex-1 lg:flex-col lg:justify-center lg:p-8' : ''}`}>
        <h3 className={`font-bold text-white transition group-hover:text-forge-400 ${featured ? 'text-2xl' : 'text-lg'}`}>
          {event.title}
        </h3>
        <p className={`mt-2 text-gray-400 ${featured ? 'line-clamp-3 text-base' : 'line-clamp-2 text-sm'}`}>
          {event.description}
        </p>
        <div className="mt-4 flex flex-wrap items-center gap-4 text-sm text-gray-500">
          <span className="flex items-center gap-1.5">
            <Calendar className="h-4 w-4 shrink-0 text-forge-500" />
            {formatDate(event.start_date)}
          </span>
          {event.venue && (
            <span className="flex items-center gap-1.5">
              <MapPin className="h-4 w-4 shrink-0 text-forge-500" />
              {event.venue.name}, {event.venue.city}
            </span>
          )}
        </div>
        {available > 0 && (
          <p className="mt-3 text-xs font-medium text-emerald-400/80">{available.toLocaleString()} tickets left</p>
        )}
      </div>
    </Link>
  )
}
