export interface ApiResponse<T = unknown> {
  success: boolean
  message: string
  data?: T
  meta?: PaginationMeta
  errors?: Record<string, string>
}

export interface PaginationMeta {
  page: number
  limit: number
  total: number
  total_pages: number
  has_next: boolean
  has_prev: boolean
}

export interface User {
  id: string
  email: string
  first_name: string
  last_name: string
  full_name: string
  phone?: string
  avatar_url?: string
  role: string
  email_verified: boolean
}

export interface AuthData {
  user: User
  access_token: string
  refresh_token: string
  expires_at: string
}

export interface Category {
  id: string
  name: string
  slug: string
  description?: string
  icon?: string
}

export interface TicketType {
  id: string
  name: string
  kind: string
  description?: string
  price: number
  currency: string
  quantity: number
  sold_count: number
  available_quantity: number
  max_per_order: number
}

export interface Event {
  id: string
  title: string
  slug: string
  description: string
  capacity: number
  start_date: string
  end_date: string
  status: string
  banner_url?: string
  price_from?: number
  ticket_types?: TicketType[]
  category?: Category
  venue?: {
    id: string
    name: string
    city: string
    country: string
    address_line1: string
  }
}

export interface Order {
  id: string
  order_number: string
  status: string
  subtotal_amount: number
  discount_amount: number
  total_amount: number
  currency: string
  created_at: string
  items?: Array<{
    id: string
    quantity: number
    unit_price: number
    total_price: number
  }>
}

export interface Ticket {
  id: string
  ticket_code: string
  status: string
  event_id: string
  created_at: string
  qr_code?: string
  checked_in_at?: string
}

export interface Notification {
  id: string
  type: string
  title: string
  message: string
  status: string
  created_at: string
}

export interface DashboardStats {
  total_users: number
  total_events: number
  total_orders: number
  total_revenue: number
  active_reservations: number
  tickets_sold: number
}

export interface Organization {
  id: string
  name: string
  slug: string
}
