import { useState } from 'react'
import { useQuery } from '@tanstack/react-query'
import { QrCode, Ticket as TicketIcon } from 'lucide-react'
import { ticketApi } from '../api'
import { LoadingSpinner, EmptyState } from '../components/ui'
import { formatDate } from '../lib/utils'

export function TicketsPage() {
  const [selectedQR, setSelectedQR] = useState<string | null>(null)

  const { data, isLoading } = useQuery({
    queryKey: ['tickets'],
    queryFn: () => ticketApi.list().then((r) => r.data),
  })

  const tickets = data?.data || []

  const loadQR = async (id: string) => {
    const res = await ticketApi.getQR(id)
    setSelectedQR(res.data.data?.qr_code || null)
  }

  return (
    <div className="mx-auto max-w-4xl px-4 py-10 sm:px-6">
      <h1 className="text-3xl font-bold text-white mb-2">My Tickets</h1>
      <p className="text-gray-400 mb-8">Your event tickets with QR codes for check-in</p>

      {isLoading ? (
        <LoadingSpinner />
      ) : tickets.length === 0 ? (
        <EmptyState title="No tickets yet" description="Complete a purchase to get your tickets." />
      ) : (
        <div className="space-y-4">
          {tickets.map((ticket) => (
            <div
              key={ticket.id}
              className="flex items-center justify-between rounded-xl border border-surface-600 bg-surface-800 p-6"
            >
              <div className="flex items-center gap-4">
                <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-forge-500/20">
                  <TicketIcon className="h-5 w-5 text-forge-400" />
                </div>
                <div>
                  <p className="font-mono font-medium text-white">{ticket.ticket_code}</p>
                  <p className="text-sm text-gray-400">{formatDate(ticket.created_at)}</p>
                </div>
              </div>
              <div className="flex items-center gap-3">
                <span className="rounded-full bg-surface-600 px-2.5 py-0.5 text-xs uppercase text-gray-400">
                  {ticket.status}
                </span>
                <button
                  onClick={() => loadQR(ticket.id)}
                  className="flex items-center gap-1.5 rounded-lg border border-surface-500 px-3 py-1.5 text-sm text-gray-300 hover:bg-surface-700"
                >
                  <QrCode className="h-4 w-4" />
                  QR
                </button>
              </div>
            </div>
          ))}
        </div>
      )}

      {selectedQR && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 p-4"
          onClick={() => setSelectedQR(null)}
        >
          <div className="rounded-2xl bg-white p-6" onClick={(e) => e.stopPropagation()}>
            <img src={`data:image/png;base64,${selectedQR}`} alt="QR Code" className="h-64 w-64" />
            <p className="mt-4 text-center text-sm text-gray-600">Show this at the venue entrance</p>
          </div>
        </div>
      )}
    </div>
  )
}
