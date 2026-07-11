import type { ApiResponse, Category, Event } from '../types/api'
import { api } from './client'
import {
  demoCategories,
  filterDemoEvents,
  getDemoEvent,
  searchDemoEvents,
} from '../data/demoEvents'

function demoListResponse(events: Event[]): ApiResponse<Event[]> {
  return {
    success: true,
    message: 'Events retrieved (demo)',
    data: events,
    meta: {
      page: 1,
      limit: events.length,
      total: events.length,
      total_pages: 1,
      has_next: false,
      has_prev: false,
    },
  }
}

async function fetchEvents(
  fetcher: () => Promise<{ data: ApiResponse<Event[]> }>,
  fallback: Event[]
): Promise<ApiResponse<Event[]>> {
  try {
    const { data } = await fetcher()
    if (data.success && data.data && data.data.length > 0) {
      return data
    }
  } catch {
    // API unreachable — use demo data
  }
  return demoListResponse(fallback)
}

export const eventApi = {
  list: async (params?: Record<string, string>) => {
    const categoryId = params?.category_id
    const categorySlug = categoryId
      ? demoCategories.find((c) => c.id === categoryId)?.slug
      : undefined
    const fallback = filterDemoEvents(categorySlug)

    return {
      data: await fetchEvents(
        () => api.get<ApiResponse<Event[]>>('/api/v1/events', { params: { ...params, status: 'published' } }),
        fallback
      ),
    }
  },

  search: async (q: string, params?: Record<string, string>) => ({
    data: await fetchEvents(
      () => api.get<ApiResponse<Event[]>>('/api/v1/events/search', { params: { q, ...params } }),
      searchDemoEvents(q)
    ),
  }),

  getById: async (id: string) => {
    try {
      const { data } = await api.get<ApiResponse<Event>>(`/api/v1/events/${id}`)
      if (data.success && data.data) {
        return { data }
      }
    } catch {
      /* fall through */
    }
    const demo = getDemoEvent(id)
    if (demo) {
      return { data: { success: true, message: 'Event retrieved (demo)', data: demo } }
    }
    throw new Error('Event not found')
  },

  categories: async () => {
    try {
      const { data } = await api.get<ApiResponse<Category[]>>('/api/v1/categories')
      if (data.success && data.data && data.data.length > 0) {
        return { data }
      }
    } catch {
      /* fall through */
    }
    return {
      data: { success: true, message: 'Categories retrieved (demo)', data: demoCategories },
    }
  },
}

// Re-export other APIs from index - actually I'll update index.ts to import eventApi from here
