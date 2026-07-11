import { useQuery } from '@tanstack/react-query'
import { Users, Calendar, ShoppingCart, DollarSign, Ticket, Clock } from 'lucide-react'
import { adminApi } from '../api'
import { LoadingSpinner } from '../components/ui'
import { formatPrice } from '../lib/utils'

const statCards = [
  { key: 'total_users', label: 'Total Users', icon: Users, format: (v: number) => v.toLocaleString() },
  { key: 'total_events', label: 'Total Events', icon: Calendar, format: (v: number) => v.toLocaleString() },
  { key: 'total_orders', label: 'Total Orders', icon: ShoppingCart, format: (v: number) => v.toLocaleString() },
  { key: 'total_revenue', label: 'Total Revenue', icon: DollarSign, format: (v: number) => formatPrice(v) },
  { key: 'tickets_sold', label: 'Tickets Sold', icon: Ticket, format: (v: number) => v.toLocaleString() },
  { key: 'active_reservations', label: 'Active Reservations', icon: Clock, format: (v: number) => v.toLocaleString() },
] as const

export function AdminPage() {
  const { data, isLoading } = useQuery({
    queryKey: ['admin', 'dashboard'],
    queryFn: () => adminApi.dashboard().then((r) => r.data),
  })

  const stats = data?.data

  return (
    <div className="mx-auto max-w-7xl px-4 py-10 sm:px-6">
      <h1 className="text-3xl font-bold text-white mb-2">Admin Dashboard</h1>
      <p className="text-gray-400 mb-8">Platform overview and analytics</p>

      {isLoading ? (
        <LoadingSpinner />
      ) : stats ? (
        <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
          {statCards.map(({ key, label, icon: Icon, format }) => (
            <div
              key={key}
              className="rounded-2xl border border-surface-600 bg-surface-800 p-6"
            >
              <div className="flex items-center justify-between">
                <div>
                  <p className="text-sm text-gray-400">{label}</p>
                  <p className="mt-2 text-2xl font-bold text-white">
                    {format(stats[key as keyof typeof stats] as number)}
                  </p>
                </div>
                <div className="flex h-12 w-12 items-center justify-center rounded-xl bg-forge-500/20">
                  <Icon className="h-6 w-6 text-forge-400" />
                </div>
              </div>
            </div>
          ))}
        </div>
      ) : (
        <p className="text-gray-500">Unable to load dashboard stats</p>
      )}
    </div>
  )
}
