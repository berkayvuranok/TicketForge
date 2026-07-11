import { clsx, type ClassValue } from 'clsx'

export function cn(...inputs: ClassValue[]) {
  return clsx(inputs)
}

export function formatPrice(cents: number, currency = 'USD') {
  return new Intl.NumberFormat('en-US', { style: 'currency', currency }).format(cents / 100)
}

export function formatDate(date: string) {
  return new Intl.DateTimeFormat('en-US', {
    weekday: 'short',
    month: 'short',
    day: 'numeric',
    year: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }).format(new Date(date))
}

export function formatShortDate(date: string) {
  return new Intl.DateTimeFormat('en-US', {
    month: 'short',
    day: 'numeric',
  }).format(new Date(date))
}

export function ticketKindLabel(kind: string) {
  const labels: Record<string, string> = {
    vip: 'VIP',
    standard: 'Standard',
    student: 'Student',
    early_bird: 'Early Bird',
  }
  return labels[kind] || kind
}

export function ticketKindColor(kind: string) {
  const colors: Record<string, string> = {
    vip: 'bg-amber-500/20 text-amber-300 border-amber-500/30',
    standard: 'bg-blue-500/20 text-blue-300 border-blue-500/30',
    student: 'bg-emerald-500/20 text-emerald-300 border-emerald-500/30',
    early_bird: 'bg-purple-500/20 text-purple-300 border-purple-500/30',
  }
  return colors[kind] || 'bg-surface-600 text-gray-300'
}
