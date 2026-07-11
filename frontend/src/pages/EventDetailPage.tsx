import { useState } from 'react'
import { useParams, useNavigate, Link } from 'react-router-dom'
import { useQuery, useMutation } from '@tanstack/react-query'
import { Calendar, MapPin, Users, CheckCircle2 } from 'lucide-react'
import { eventApi, reservationApi, orderApi, paymentApi } from '../api'
import { LoadingSpinner } from '../components/ui'
import { TicketSelector } from '../components/TicketSelector'
import { formatDate, formatPrice, Badge } from '../components/ui'
import { useAuthStore } from '../store/authStore'

export function EventDetailPage() {
  const { id } = useParams<{ id: string }>()
  const navigate = useNavigate()
  const { isAuthenticated } = useAuthStore()
  const [quantities, setQuantities] = useState<Record<string, number>>({})
  const [bookingSuccess, setBookingSuccess] = useState(false)

  const { data, isLoading, error } = useQuery({
    queryKey: ['event', id],
    queryFn: () => eventApi.getById(id!).then((r) => r.data),
    enabled: !!id,
  })

  const bookMutation = useMutation({
    mutationFn: async () => {
      const selected = Object.entries(quantities).find(([, qty]) => qty > 0)
      if (!selected) throw new Error('Select a ticket type')

      const [ticketTypeId, quantity] = selected

      const reservation = await reservationApi.create({
        event_id: id!,
        ticket_type_id: ticketTypeId,
        quantity,
      })

      const reservationId = (reservation.data.data as { id: string }).id
      const order = await orderApi.create({ reservation_id: reservationId })
      const orderId = (order.data.data as { id: string }).id

      const intent = await paymentApi.createIntent(orderId)
      const intentId = (intent.data.data as { id: string }).id
      await paymentApi.confirm(intentId)

      return orderId
    },
    onSuccess: () => {
      setBookingSuccess(true)
    },
  })

  const event = data?.data
  const ticketTypes = event?.ticket_types || []

  const handleQuantityChange = (ticketTypeId: string, delta: number) => {
    setQuantities((prev) => {
      const next = { ...prev }
      if (delta > 0) {
        return { [ticketTypeId]: (prev[ticketTypeId] || 0) + 1 }
      }
      const current = prev[ticketTypeId] || 0
      if (current <= 1) {
        delete next[ticketTypeId]
      } else {
        next[ticketTypeId] = current - 1
      }
      return next
    })
  }

  const handleBook = () => {
    if (!isAuthenticated) {
      navigate('/login', { state: { from: `/events/${id}` } })
      return
    }
    bookMutation.mutate()
  }

  if (isLoading) return <LoadingSpinner />
  if (error || !event) {
    return (
      <div className="mx-auto max-w-7xl px-4 py-16 text-center">
        <p className="text-gray-400">Event not found</p>
        <Link to="/events" className="mt-4 inline-block text-forge-400 hover:text-forge-300">
          ← Back to events
        </Link>
      </div>
    )
  }

  if (bookingSuccess) {
    return (
      <div className="mx-auto max-w-lg px-4 py-20 text-center">
        <div className="rounded-2xl border border-emerald-500/30 bg-emerald-500/10 p-10">
          <CheckCircle2 className="mx-auto h-16 w-16 text-emerald-400" />
          <h2 className="mt-6 text-2xl font-bold text-white">Booking Confirmed!</h2>
          <p className="mt-3 text-gray-400">
            Your tickets for <strong className="text-white">{event.title}</strong> are ready.
          </p>
          <div className="mt-8 flex flex-col gap-3 sm:flex-row sm:justify-center">
            <Link
              to="/tickets"
              className="rounded-xl bg-forge-500 px-6 py-3 font-medium text-white hover:bg-forge-600"
            >
              View My Tickets
            </Link>
            <Link
              to="/orders"
              className="rounded-xl border border-surface-500 px-6 py-3 font-medium text-gray-300 hover:bg-surface-700"
            >
              View Order
            </Link>
          </div>
        </div>
      </div>
    )
  }

  return (
    <div className="mx-auto max-w-7xl px-4 py-10 sm:px-6">
      <div className="grid gap-8 lg:grid-cols-3">
        <div className="lg:col-span-2">
          <div className="overflow-hidden rounded-2xl border border-surface-600 bg-surface-800/80">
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
              <div className="flex flex-wrap items-center gap-3">
                {event.category && (
                  <Badge className="border border-forge-500/30 bg-forge-500/10 text-forge-300">
                    {event.category.name}
                  </Badge>
                )}
                <Badge className="border border-emerald-500/30 bg-emerald-500/10 text-emerald-300">
                  {event.status}
                </Badge>
              </div>
              <h1 className="mt-4 text-3xl font-bold text-white lg:text-4xl">{event.title}</h1>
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
                  {event.capacity.toLocaleString()} capacity
                </span>
              </div>
              {event.price_from != null && (
                <p className="mt-4 text-lg">
                  <span className="text-gray-500">Tickets from </span>
                  <span className="font-bold text-forge-400">{formatPrice(event.price_from)}</span>
                </p>
              )}
              <div className="mt-8 border-t border-surface-600 pt-8">
                <h2 className="text-lg font-semibold text-white">About this event</h2>
                <p className="mt-4 leading-relaxed text-gray-300 whitespace-pre-wrap">{event.description}</p>
              </div>
              {event.venue && (
                <div className="mt-8 border-t border-surface-600 pt-8">
                  <h2 className="text-lg font-semibold text-white">Venue</h2>
                  <p className="mt-2 text-gray-400">
                    {event.venue.name}<br />
                    {event.venue.address_line1}, {event.venue.city}, {event.venue.country}
                  </p>
                </div>
              )}
            </div>
          </div>
        </div>

        <div className="lg:col-span-1">
          <div className="sticky top-24">
            {ticketTypes.length > 0 ? (
              <>
                <TicketSelector
                  ticketTypes={ticketTypes}
                  quantities={quantities}
                  onQuantityChange={handleQuantityChange}
                  onBook={handleBook}
                  isBooking={bookMutation.isPending}
                  isAuthenticated={isAuthenticated}
                />
                {bookMutation.isError && (
                  <p className="mt-3 text-sm text-red-400">
                    Booking failed. Please sign in and try again, or select a different ticket type.
                  </p>
                )}
              </>
            ) : (
              <div className="rounded-2xl border border-surface-600 bg-surface-800/80 p-6 text-center">
                <p className="text-gray-400">Tickets not yet available for this event.</p>
              </div>
            )}
          </div>
        </div>
      </div>
    </div>
  )
}
