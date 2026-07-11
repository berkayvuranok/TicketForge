import { api } from './client'
import type {
  ApiResponse,
  AuthData,
  Category,
  DashboardStats,
  Event,
  Notification,
  Order,
  Organization,
  PaginationMeta,
  Ticket,
  User,
} from '../types/api'

export const authApi = {
  register: (data: { email: string; password: string; first_name: string; last_name: string }) =>
    api.post<ApiResponse<AuthData>>('/api/v1/auth/register', data),
  login: (data: { email: string; password: string }) =>
    api.post<ApiResponse<AuthData>>('/api/v1/auth/login', data),
  logout: (refreshToken?: string) =>
    api.post<ApiResponse>('/api/v1/auth/logout', { refresh_token: refreshToken }),
}

export const userApi = {
  getProfile: () => api.get<ApiResponse<User>>('/api/v1/users/me'),
  updateProfile: (data: { first_name?: string; last_name?: string; phone?: string }) =>
    api.put<ApiResponse<User>>('/api/v1/users/me', data),
  changePassword: (data: { current_password: string; new_password: string }) =>
    api.put<ApiResponse>('/api/v1/users/me/password', data),
}

export const eventApi = {
  list: (params?: Record<string, string>) =>
    api.get<ApiResponse<Event[]>>('/api/v1/events', { params: { ...params, status: 'published' } }),
  search: (q: string, params?: Record<string, string>) =>
    api.get<ApiResponse<Event[]>>('/api/v1/events/search', { params: { q, ...params } }),
  getById: (id: string) => api.get<ApiResponse<Event>>(`/api/v1/events/${id}`),
  categories: () => api.get<ApiResponse<Category[]>>('/api/v1/categories'),
}

export const reservationApi = {
  create: (data: { event_id: string; ticket_type_id: string; quantity: number }) =>
    api.post<ApiResponse>('/api/v1/reservations', data),
}

export const orderApi = {
  create: (data: { reservation_id: string; promo_code?: string }) =>
    api.post<ApiResponse<Order>>('/api/v1/orders', data),
  list: (params?: Record<string, string>) =>
    api.get<ApiResponse<Order[]>>('/api/v1/orders', { params }),
  getById: (id: string) => api.get<ApiResponse<Order>>(`/api/v1/orders/${id}`),
}

export const paymentApi = {
  createIntent: (orderId: string) =>
    api.post<ApiResponse>('/api/v1/payments/intent', { order_id: orderId }),
  confirm: (intentId: string) =>
    api.post<ApiResponse>(`/api/v1/payments/${intentId}/confirm`),
}

export const ticketApi = {
  list: () => api.get<ApiResponse<Ticket[]>>('/api/v1/tickets'),
  getQR: (id: string) => api.get<ApiResponse<Ticket>>(`/api/v1/tickets/${id}/qr`),
}

export const notificationApi = {
  list: () => api.get<ApiResponse<Notification[]>>('/api/v1/notifications'),
  markAsRead: (id: string) => api.put<ApiResponse>(`/api/v1/notifications/${id}/read`),
  markAllAsRead: () => api.put<ApiResponse>('/api/v1/notifications/read-all'),
}

export const organizationApi = {
  list: () => api.get<ApiResponse<Organization[]>>('/api/v1/organizations'),
  create: (data: { name: string; slug: string; description?: string }) =>
    api.post<ApiResponse<Organization>>('/api/v1/organizations', data),
}

export const adminApi = {
  dashboard: () => api.get<ApiResponse<DashboardStats>>('/api/v1/admin/dashboard'),
}

export type { PaginationMeta }
