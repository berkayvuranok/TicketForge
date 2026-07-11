import { Link, NavLink, useNavigate } from 'react-router-dom'
import { Ticket, Menu, X, LogOut, User, LayoutDashboard } from 'lucide-react'
import { useState } from 'react'
import { useAuthStore } from '../store/authStore'
import { authApi } from '../api'
import { cn } from '../lib/utils'

const navLinks = [
  { to: '/events', label: 'Events' },
  { to: '/orders', label: 'Orders', auth: true },
  { to: '/tickets', label: 'My Tickets', auth: true },
  { to: '/organizations', label: 'Organizations', auth: true },
]

export function Navbar() {
  const { user, isAuthenticated, logout, refreshToken } = useAuthStore()
  const navigate = useNavigate()
  const [mobileOpen, setMobileOpen] = useState(false)

  const handleLogout = async () => {
    try {
      await authApi.logout(refreshToken || undefined)
    } catch {
      /* ignore */
    }
    logout()
    navigate('/login')
  }

  const isAdmin = user?.role === 'admin' || user?.role === 'super_admin'

  return (
    <header className="sticky top-0 z-50 border-b border-surface-600/50 bg-surface-900/80 backdrop-blur-xl">
      <div className="mx-auto flex h-16 max-w-7xl items-center justify-between px-4 sm:px-6">
        <Link to="/" className="flex items-center gap-2">
          <div className="flex h-9 w-9 items-center justify-center rounded-lg bg-forge-500">
            <Ticket className="h-5 w-5 text-white" />
          </div>
          <span className="text-xl font-bold tracking-tight">
            Ticket<span className="text-forge-500">Forge</span>
          </span>
        </Link>

        <nav className="hidden items-center gap-1 md:flex">
          {navLinks
            .filter((l) => !l.auth || isAuthenticated)
            .map((link) => (
              <NavLink
                key={link.to}
                to={link.to}
                className={({ isActive }) =>
                  cn(
                    'rounded-lg px-4 py-2 text-sm font-medium transition',
                    isActive ? 'bg-surface-700 text-forge-400' : 'text-gray-400 hover:text-white'
                  )
                }
              >
                {link.label}
              </NavLink>
            ))}
          {isAdmin && (
            <NavLink
              to="/admin"
              className={({ isActive }) =>
                cn(
                  'flex items-center gap-1.5 rounded-lg px-4 py-2 text-sm font-medium transition',
                  isActive ? 'bg-surface-700 text-forge-400' : 'text-gray-400 hover:text-white'
                )
              }
            >
              <LayoutDashboard className="h-4 w-4" />
              Admin
            </NavLink>
          )}
        </nav>

        <div className="hidden items-center gap-3 md:flex">
          {isAuthenticated ? (
            <>
              <Link
                to="/profile"
                className="flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-gray-300 hover:bg-surface-700"
              >
                <User className="h-4 w-4" />
                {user?.first_name}
              </Link>
              <button
                onClick={handleLogout}
                className="flex items-center gap-2 rounded-lg px-3 py-2 text-sm text-gray-400 hover:bg-surface-700 hover:text-white"
              >
                <LogOut className="h-4 w-4" />
                Logout
              </button>
            </>
          ) : (
            <>
              <Link to="/login" className="rounded-lg px-4 py-2 text-sm font-medium text-gray-300 hover:text-white">
                Login
              </Link>
              <Link
                to="/register"
                className="rounded-lg bg-forge-500 px-4 py-2 text-sm font-medium text-white hover:bg-forge-600 transition"
              >
                Sign Up
              </Link>
            </>
          )}
        </div>

        <button className="md:hidden" onClick={() => setMobileOpen(!mobileOpen)}>
          {mobileOpen ? <X className="h-6 w-6" /> : <Menu className="h-6 w-6" />}
        </button>
      </div>

      {mobileOpen && (
        <div className="border-t border-surface-600 bg-surface-800 px-4 py-4 md:hidden">
          {navLinks
            .filter((l) => !l.auth || isAuthenticated)
            .map((link) => (
              <Link
                key={link.to}
                to={link.to}
                onClick={() => setMobileOpen(false)}
                className="block rounded-lg px-4 py-3 text-gray-300 hover:bg-surface-700"
              >
                {link.label}
              </Link>
            ))}
        </div>
      )}
    </header>
  )
}

export function Footer() {
  return (
    <footer className="mt-auto border-t border-surface-600/50 bg-surface-800 py-8">
      <div className="mx-auto max-w-7xl px-4 text-center text-sm text-gray-500">
        <p>&copy; {new Date().getFullYear()} TicketForge. Enterprise Event Booking Platform.</p>
      </div>
    </footer>
  )
}

export function Layout({ children }: { children: React.ReactNode }) {
  return (
    <div className="flex min-h-screen flex-col">
      <Navbar />
      <main className="flex-1">{children}</main>
      <Footer />
    </div>
  )
}
