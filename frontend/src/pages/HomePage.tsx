import { Link } from 'react-router-dom'
import { useQuery } from '@tanstack/react-query'
import { ArrowRight, Music, Film, Trophy, Cpu, Sparkles, Shield, Zap, QrCode } from 'lucide-react'
import { eventApi } from '../api'
import { EventCard } from '../components/EventCard'
import { LoadingSpinner, SectionHeader } from '../components/ui'
import { Button } from '../components/ui'

const categories = [
  { slug: 'music', label: 'Concerts', icon: Music, color: 'from-pink-500/20 to-rose-500/10' },
  { slug: 'arts', label: 'Cinema & Arts', icon: Film, color: 'from-violet-500/20 to-purple-500/10' },
  { slug: 'sports', label: 'Sports', icon: Trophy, color: 'from-emerald-500/20 to-green-500/10' },
  { slug: 'technology', label: 'Tech & Conferences', icon: Cpu, color: 'from-blue-500/20 to-cyan-500/10' },
]

const features = [
  { icon: Zap, title: 'Instant Booking', desc: 'Reserve seats in seconds with real-time availability' },
  { icon: Shield, title: 'Secure Payments', desc: 'Enterprise-grade payment processing and fraud protection' },
  { icon: QrCode, title: 'QR Check-in', desc: 'Digital tickets with one-scan venue entry' },
]

export function HomePage() {
  const { data, isLoading } = useQuery({
    queryKey: ['events', 'featured'],
    queryFn: () => eventApi.list({ limit: '6' }).then((r) => r.data),
  })

  const events = data?.data || []
  const heroEvent = events[0]
  const restEvents = events.slice(1)

  return (
    <div>
      {/* Hero */}
      <section className="relative overflow-hidden border-b border-surface-600/50">
        <div className="absolute inset-0">
          {heroEvent?.banner_url && (
            <img
              src={heroEvent.banner_url}
              alt=""
              className="h-full w-full object-cover opacity-20 blur-sm scale-105"
            />
          )}
          <div className="absolute inset-0 bg-gradient-to-r from-surface-950 via-surface-950/95 to-surface-950/80" />
          <div className="absolute inset-0 bg-[radial-gradient(ellipse_at_top_right,_var(--tw-gradient-stops))] from-forge-500/15 via-transparent to-transparent" />
        </div>

        <div className="relative mx-auto max-w-7xl px-4 py-20 sm:px-6 lg:py-28">
          <div className="grid items-center gap-12 lg:grid-cols-2">
            <div>
              <div className="mb-6 inline-flex items-center gap-2 rounded-full border border-forge-500/30 bg-forge-500/10 px-4 py-1.5 text-sm text-forge-300">
                <Sparkles className="h-4 w-4" />
                Turkey's Premier Event Platform
              </div>
              <h1 className="text-4xl font-extrabold leading-tight tracking-tight text-white sm:text-5xl lg:text-6xl">
                Concerts, cinema, sports &{' '}
                <span className="text-gradient">more — all in one place</span>
              </h1>
              <p className="mt-6 max-w-lg text-lg leading-relaxed text-gray-400">
                Book tickets for live concerts, film premieres, derby matches, and tech conferences.
                Secure checkout, instant confirmation, QR entry at the door.
              </p>
              <div className="mt-10 flex flex-wrap gap-4">
                <Link to="/events">
                  <Button size="lg">
                    Explore Events
                    <ArrowRight className="h-5 w-5" />
                  </Button>
                </Link>
                <Link to="/register">
                  <Button variant="outline" size="lg">
                    Create Free Account
                  </Button>
                </Link>
              </div>

              <div className="mt-12 grid grid-cols-3 gap-6 border-t border-surface-600/50 pt-8">
                {[
                  { value: '6+', label: 'Live Events' },
                  { value: '50K+', label: 'Seats Available' },
                  { value: '4', label: 'Categories' },
                ].map((stat) => (
                  <div key={stat.label}>
                    <p className="text-2xl font-bold text-forge-400">{stat.value}</p>
                    <p className="text-sm text-gray-500">{stat.label}</p>
                  </div>
                ))}
              </div>
            </div>

            {heroEvent && (
              <div className="hidden lg:block">
                <EventCard event={heroEvent} featured />
              </div>
            )}
          </div>
        </div>
      </section>

      {/* Categories */}
      <section className="border-b border-surface-600/50 bg-surface-900/50 py-16">
        <div className="mx-auto max-w-7xl px-4 sm:px-6">
          <SectionHeader title="Browse by Category" subtitle="Find exactly what you're looking for" />
          <div className="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
            {categories.map(({ slug, label, icon: Icon, color }) => (
              <Link
                key={slug}
                to={`/events?category=${slug}`}
                className="group flex items-center gap-4 rounded-2xl border border-surface-600/80 bg-surface-800/60 p-5 transition hover:border-forge-500/40 hover:bg-surface-800"
              >
                <div className={`flex h-12 w-12 items-center justify-center rounded-xl bg-gradient-to-br ${color}`}>
                  <Icon className="h-6 w-6 text-white" />
                </div>
                <div>
                  <p className="font-semibold text-white group-hover:text-forge-400 transition">{label}</p>
                  <p className="text-xs text-gray-500">View events →</p>
                </div>
              </Link>
            ))}
          </div>
        </div>
      </section>

      {/* Featured Events */}
      <section className="mx-auto max-w-7xl px-4 py-16 sm:px-6">
        <SectionHeader
          title="Trending Events"
          subtitle="Don't miss out — tickets are selling fast"
          action={
            <Link to="/events" className="text-sm font-medium text-forge-400 hover:text-forge-300">
              View all events →
            </Link>
          }
        />
        {isLoading ? (
          <LoadingSpinner />
        ) : events.length === 0 ? (
          <div className="rounded-2xl border border-dashed border-surface-600 py-16 text-center">
            <p className="text-gray-400">Loading events... Run <code className="text-forge-400">make seed</code> if the database is empty.</p>
          </div>
        ) : (
          <div className="grid gap-6 sm:grid-cols-2 lg:grid-cols-3">
            {(restEvents.length > 0 ? restEvents : events).map((event) => (
              <EventCard key={event.id} event={event} />
            ))}
          </div>
        )}
      </section>

      {/* Features */}
      <section className="border-t border-surface-600/50 bg-surface-900/30 py-16">
        <div className="mx-auto max-w-7xl px-4 sm:px-6">
          <SectionHeader title="Why TicketForge?" subtitle="Built for seamless event experiences" />
          <div className="grid gap-6 md:grid-cols-3">
            {features.map(({ icon: Icon, title, desc }) => (
              <div key={title} className="glass rounded-2xl p-6">
                <div className="mb-4 flex h-11 w-11 items-center justify-center rounded-xl bg-forge-500/15">
                  <Icon className="h-5 w-5 text-forge-400" />
                </div>
                <h3 className="font-semibold text-white">{title}</h3>
                <p className="mt-2 text-sm leading-relaxed text-gray-500">{desc}</p>
              </div>
            ))}
          </div>
        </div>
      </section>
    </div>
  )
}
