import type { TicketType } from '../types/api'
import { formatPrice, ticketKindLabel, ticketKindColor, Badge, Button } from '../components/ui'
import { Minus, Plus, ShoppingCart } from 'lucide-react'

interface Props {
  ticketTypes: TicketType[]
  quantities: Record<string, number>
  onQuantityChange: (ticketTypeId: string, delta: number) => void
  onBook: () => void
  isBooking: boolean
  isAuthenticated: boolean
}

export function TicketSelector({
  ticketTypes,
  quantities,
  onQuantityChange,
  onBook,
  isBooking,
  isAuthenticated,
}: Props) {
  const total = ticketTypes.reduce((sum, tt) => {
    const qty = quantities[tt.id] || 0
    return sum + qty * tt.price
  }, 0)

  const totalQty = Object.values(quantities).reduce((a, b) => a + b, 0)

  return (
    <div className="rounded-2xl border border-surface-600 bg-surface-800/80 p-6">
      <h3 className="text-lg font-bold text-white">Select Tickets</h3>
      <p className="mt-1 text-sm text-gray-500">Choose your ticket type and quantity</p>

      <div className="mt-6 space-y-4">
        {ticketTypes.map((tt) => {
          const qty = quantities[tt.id] || 0
          const soldOut = tt.available_quantity <= 0
          return (
            <div
              key={tt.id}
              className={`rounded-xl border p-4 transition ${soldOut ? 'border-surface-600 opacity-50' : 'border-surface-600 hover:border-forge-500/30'}`}
            >
              <div className="flex items-start justify-between gap-3">
                <div>
                  <div className="flex items-center gap-2">
                    <span className="font-semibold text-white">{tt.name}</span>
                    <Badge className={`border ${ticketKindColor(tt.kind)}`}>
                      {ticketKindLabel(tt.kind)}
                    </Badge>
                  </div>
                  {tt.description && <p className="mt-1 text-xs text-gray-500">{tt.description}</p>}
                  <p className="mt-2 text-sm text-gray-500">
                    {soldOut ? 'Sold out' : `${tt.available_quantity} available · max ${tt.max_per_order}/order`}
                  </p>
                </div>
                <span className="text-lg font-bold text-forge-400">{formatPrice(tt.price)}</span>
              </div>

              {!soldOut && (
                <div className="mt-4 flex items-center justify-between">
                  <div className="flex items-center gap-3">
                    <button
                      type="button"
                      onClick={() => onQuantityChange(tt.id, -1)}
                      disabled={qty <= 0}
                      className="flex h-8 w-8 items-center justify-center rounded-lg border border-surface-500 text-gray-400 hover:bg-surface-700 disabled:opacity-30"
                    >
                      <Minus className="h-4 w-4" />
                    </button>
                    <span className="w-6 text-center font-medium text-white">{qty}</span>
                    <button
                      type="button"
                      onClick={() => onQuantityChange(tt.id, 1)}
                      disabled={qty >= tt.max_per_order || qty >= tt.available_quantity}
                      className="flex h-8 w-8 items-center justify-center rounded-lg border border-surface-500 text-gray-400 hover:bg-surface-700 disabled:opacity-30"
                    >
                      <Plus className="h-4 w-4" />
                    </button>
                  </div>
                  {qty > 0 && (
                    <span className="text-sm font-medium text-gray-400">
                      {formatPrice(qty * tt.price)}
                    </span>
                  )}
                </div>
              )}
            </div>
          )
        })}
      </div>

      <div className="mt-6 border-t border-surface-600 pt-6">
        <div className="flex items-center justify-between">
          <span className="text-gray-400">Total ({totalQty} tickets)</span>
          <span className="text-2xl font-bold text-white">{formatPrice(total)}</span>
        </div>
        <Button
          className="mt-4 w-full"
          size="lg"
          disabled={totalQty === 0 || isBooking}
          onClick={onBook}
        >
          <ShoppingCart className="h-5 w-5" />
          {!isAuthenticated ? 'Sign in to Book' : isBooking ? 'Processing...' : 'Book Now'}
        </Button>
      </div>
    </div>
  )
}
