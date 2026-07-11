import { useQuery } from '@tanstack/react-query'
import { ShoppingBag } from 'lucide-react'
import { orderApi } from '../api'
import { LoadingSpinner, EmptyState } from '../components/ui'
import { formatPrice, formatDate } from '../lib/utils'

export function OrdersPage() {
  const { data, isLoading } = useQuery({
    queryKey: ['orders'],
    queryFn: () => orderApi.list().then((r) => r.data),
  })

  const orders = data?.data || []

  return (
    <div className="mx-auto max-w-4xl px-4 py-10 sm:px-6">
      <h1 className="text-3xl font-bold text-white mb-2">Order History</h1>
      <p className="text-gray-400 mb-8">View your past and current orders</p>

      {isLoading ? (
        <LoadingSpinner />
      ) : orders.length === 0 ? (
        <EmptyState title="No orders yet" description="Book an event to see your orders here." />
      ) : (
        <div className="space-y-4">
          {orders.map((order) => (
            <div
              key={order.id}
              className="flex items-center justify-between rounded-xl border border-surface-600 bg-surface-800 p-6"
            >
              <div className="flex items-center gap-4">
                <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-forge-500/20">
                  <ShoppingBag className="h-5 w-5 text-forge-400" />
                </div>
                <div>
                  <p className="font-medium text-white">{order.order_number}</p>
                  <p className="text-sm text-gray-400">{formatDate(order.created_at)}</p>
                </div>
              </div>
              <div className="text-right">
                <p className="font-semibold text-forge-400">
                  {formatPrice(order.total_amount, order.currency)}
                </p>
                <span className="inline-block mt-1 rounded-full bg-surface-600 px-2.5 py-0.5 text-xs uppercase text-gray-400">
                  {order.status}
                </span>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
