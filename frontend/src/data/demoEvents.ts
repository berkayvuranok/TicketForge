import type { Category, Event } from '../types/api'

const categories: Record<string, Category> = {
  music: { id: 'demo-cat-music', name: 'Music', slug: 'music' },
  arts: { id: 'demo-cat-arts', name: 'Arts', slug: 'arts' },
  sports: { id: 'demo-cat-sports', name: 'Sports', slug: 'sports' },
  technology: { id: 'demo-cat-tech', name: 'Technology', slug: 'technology' },
}

const future = (months: number, day: number, hour: number) => {
  const d = new Date()
  d.setMonth(d.getMonth() + months)
  d.setDate(day)
  d.setHours(hour, 0, 0, 0)
  return d.toISOString()
}

export const demoEvents: Event[] = [
  {
    id: 'demo-1',
    title: 'Coldplay — Music of the Spheres World Tour',
    slug: 'coldplay-music-of-spheres-istanbul',
    description:
      'Experience Coldplay live at Zorlu PSM. Premium sound, stunning visuals, and wristband light show included.',
    capacity: 2500,
    start_date: future(2, 15, 20),
    end_date: future(2, 15, 23),
    status: 'published',
    banner_url: 'https://images.unsplash.com/photo-1459749411175-04bf5292ceea?w=1200&q=80',
    price_from: 12000,
    category: categories.music,
    venue: { id: 'v1', name: 'Zorlu PSM', city: 'Istanbul', country: 'Turkey', address_line1: 'Zorlu Center' },
    ticket_types: [
      { id: 't1', name: 'Early Bird', kind: 'early_bird', price: 12000, currency: 'USD', quantity: 500, sold_count: 0, available_quantity: 500, max_per_order: 4 },
    ],
  },
  {
    id: 'demo-2',
    title: 'Dune: Part Three — World Premiere Screening',
    slug: 'dune-part-three-premiere',
    description: 'IMAX format, Dolby Atmos sound, exclusive premiere Q&A with the cast.',
    capacity: 800,
    start_date: future(1, 20, 19),
    end_date: future(1, 20, 22),
    status: 'published',
    banner_url: 'https://images.unsplash.com/photo-1489599849927-2ee91cede3ba?w=1200&q=80',
    price_from: 8000,
    category: categories.arts,
    venue: { id: 'v2', name: 'Cinemaximum Arena', city: 'Istanbul', country: 'Turkey', address_line1: 'Kanyon Mall' },
    ticket_types: [
      { id: 't2', name: 'Student', kind: 'student', price: 8000, currency: 'USD', quantity: 100, sold_count: 0, available_quantity: 100, max_per_order: 2 },
    ],
  },
  {
    id: 'demo-3',
    title: 'Galatasaray vs Fenerbahce — Turkish Super Lig',
    slug: 'galatasaray-fenerbahce-derby',
    description: 'The biggest derby in Turkish football at Turk Telekom Stadium.',
    capacity: 52000,
    start_date: future(1, 5, 20),
    end_date: future(1, 5, 22),
    status: 'published',
    banner_url: 'https://images.unsplash.com/photo-1574629810360-7efbbe195018?w=1200&q=80',
    price_from: 35000,
    category: categories.sports,
    venue: { id: 'v3', name: 'Turk Telekom Stadium', city: 'Istanbul', country: 'Turkey', address_line1: 'Aydınlı Yolu' },
    ticket_types: [
      { id: 't3', name: 'General Admission', kind: 'standard', price: 35000, currency: 'USD', quantity: 30000, sold_count: 0, available_quantity: 30000, max_per_order: 8 },
    ],
  },
  {
    id: 'demo-4',
    title: 'GoConf 2026 — Istanbul Edition',
    slug: 'goconf-2026-istanbul',
    description: "Turkey's largest Go developer conference. 2 days of talks, workshops, and networking.",
    capacity: 1500,
    start_date: future(3, 10, 9),
    end_date: future(3, 11, 18),
    status: 'published',
    banner_url: 'https://images.unsplash.com/photo-1540575467063-178a50c2df87?w=1200&q=80',
    price_from: 35000,
    category: categories.technology,
    venue: { id: 'v4', name: 'IF Performance Hall', city: 'Istanbul', country: 'Turkey', address_line1: 'Harbiye Mah.' },
    ticket_types: [
      { id: 't4', name: 'Early Bird', kind: 'early_bird', price: 35000, currency: 'USD', quantity: 300, sold_count: 0, available_quantity: 300, max_per_order: 3 },
    ],
  },
  {
    id: 'demo-5',
    title: 'Tarkan — Harbiye Açıkhava Konseri',
    slug: 'tarkan-harbiye-konseri',
    description: "Turkey's biggest pop star returns to the stage with new tracks and timeless hits.",
    capacity: 5000,
    start_date: future(4, 1, 21),
    end_date: future(4, 1, 24),
    status: 'published',
    banner_url: 'https://images.unsplash.com/photo-1506157786151-b8491531f063?w=1200&q=80',
    price_from: 16000,
    category: categories.music,
    venue: { id: 'v1', name: 'Zorlu PSM', city: 'Istanbul', country: 'Turkey', address_line1: 'Zorlu Center' },
    ticket_types: [
      { id: 't5', name: 'Early Bird', kind: 'early_bird', price: 16000, currency: 'USD', quantity: 800, sold_count: 0, available_quantity: 800, max_per_order: 4 },
    ],
  },
  {
    id: 'demo-6',
    title: 'Marvel Marathon — Infinity Saga',
    slug: 'marvel-infinity-saga-marathon',
    description: 'All 23 Marvel Cinematic Universe films in chronological order. 48-hour marathon event.',
    capacity: 400,
    start_date: future(2, 1, 10),
    end_date: future(2, 3, 10),
    status: 'published',
    banner_url: 'https://images.unsplash.com/photo-1536440136628-849c177e76a1?w=1200&q=80',
    price_from: 40000,
    category: categories.arts,
    venue: { id: 'v2', name: 'Cinemaximum Arena', city: 'Istanbul', country: 'Turkey', address_line1: 'Kanyon Mall' },
    ticket_types: [
      { id: 't6', name: 'Standard Pass', kind: 'standard', price: 40000, currency: 'USD', quantity: 300, sold_count: 0, available_quantity: 300, max_per_order: 4 },
    ],
  },
]

export const demoCategories: Category[] = Object.values(categories)

export function filterDemoEvents(categorySlug?: string): Event[] {
  if (!categorySlug) return demoEvents
  return demoEvents.filter((e) => e.category?.slug === categorySlug)
}

export function searchDemoEvents(query: string): Event[] {
  const q = query.toLowerCase()
  return demoEvents.filter(
    (e) =>
      e.title.toLowerCase().includes(q) ||
      e.description.toLowerCase().includes(q) ||
      e.category?.name.toLowerCase().includes(q)
  )
}

export function getDemoEvent(id: string): Event | undefined {
  return demoEvents.find((e) => e.id === id)
}
