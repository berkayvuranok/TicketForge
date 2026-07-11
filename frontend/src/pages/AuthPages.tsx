import { useState } from 'react'
import { Link, useNavigate, useLocation } from 'react-router-dom'
import { useMutation } from '@tanstack/react-query'
import { Ticket } from 'lucide-react'
import { authApi } from '../api'
import { getErrorMessage } from '../api/client'
import { useAuthStore } from '../store/authStore'

export function LoginPage() {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [error, setError] = useState('')
  const navigate = useNavigate()
  const location = useLocation()
  const setAuth = useAuthStore((s) => s.setAuth)

  const from = (location.state as { from?: { pathname: string } })?.from?.pathname || '/'

  const mutation = useMutation({
    mutationFn: () => authApi.login({ email, password }),
    onSuccess: (res) => {
      const auth = res.data.data!
      setAuth(auth.user, auth.access_token, auth.refresh_token)
      navigate(from, { replace: true })
    },
    onError: (err) => setError(getErrorMessage(err)),
  })

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    mutation.mutate()
  }

  return (
    <div className="flex min-h-[calc(100vh-8rem)] items-center justify-center px-4 py-12">
      <div className="w-full max-w-md">
        <div className="mb-8 text-center">
          <div className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-xl bg-forge-500">
            <Ticket className="h-6 w-6 text-white" />
          </div>
          <h1 className="text-2xl font-bold text-white">Welcome back</h1>
          <p className="mt-2 text-gray-400">Sign in to your TicketForge account</p>
        </div>

        <form onSubmit={handleSubmit} className="rounded-2xl border border-surface-600 bg-surface-800 p-8">
          {error && (
            <div className="mb-4 rounded-lg bg-red-500/10 border border-red-500/30 px-4 py-3 text-sm text-red-400">
              {error}
            </div>
          )}
          <div className="space-y-4">
            <div>
              <label className="block text-sm font-medium text-gray-300 mb-1.5">Email</label>
              <input
                type="email"
                required
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                className="w-full rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white placeholder-gray-500 focus:border-forge-500 focus:outline-none focus:ring-1 focus:ring-forge-500"
                placeholder="you@example.com"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-300 mb-1.5">Password</label>
              <input
                type="password"
                required
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                className="w-full rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white placeholder-gray-500 focus:border-forge-500 focus:outline-none focus:ring-1 focus:ring-forge-500"
                placeholder="••••••••"
              />
            </div>
          </div>
          <button
            type="submit"
            disabled={mutation.isPending}
            className="mt-6 w-full rounded-lg bg-forge-500 py-3 font-medium text-white hover:bg-forge-600 disabled:opacity-50 transition"
          >
            {mutation.isPending ? 'Signing in...' : 'Sign In'}
          </button>
          <p className="mt-6 text-center text-sm text-gray-400">
            Don't have an account?{' '}
            <Link to="/register" className="text-forge-400 hover:text-forge-300">
              Sign up
            </Link>
          </p>
        </form>
      </div>
    </div>
  )
}

export function RegisterPage() {
  const [form, setForm] = useState({ email: '', password: '', first_name: '', last_name: '' })
  const [error, setError] = useState('')
  const navigate = useNavigate()
  const setAuth = useAuthStore((s) => s.setAuth)

  const mutation = useMutation({
    mutationFn: () => authApi.register(form),
    onSuccess: (res) => {
      const auth = res.data.data!
      setAuth(auth.user, auth.access_token, auth.refresh_token)
      navigate('/')
    },
    onError: (err) => setError(getErrorMessage(err)),
  })

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault()
    setError('')
    mutation.mutate()
  }

  const update = (field: string, value: string) => setForm((f) => ({ ...f, [field]: value }))

  return (
    <div className="flex min-h-[calc(100vh-8rem)] items-center justify-center px-4 py-12">
      <div className="w-full max-w-md">
        <div className="mb-8 text-center">
          <h1 className="text-2xl font-bold text-white">Create your account</h1>
          <p className="mt-2 text-gray-400">Join TicketForge and start booking events</p>
        </div>

        <form onSubmit={handleSubmit} className="rounded-2xl border border-surface-600 bg-surface-800 p-8">
          {error && (
            <div className="mb-4 rounded-lg bg-red-500/10 border border-red-500/30 px-4 py-3 text-sm text-red-400">
              {error}
            </div>
          )}
          <div className="space-y-4">
            <div className="grid grid-cols-2 gap-4">
              <div>
                <label className="block text-sm font-medium text-gray-300 mb-1.5">First Name</label>
                <input
                  required
                  value={form.first_name}
                  onChange={(e) => update('first_name', e.target.value)}
                  className="w-full rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white focus:border-forge-500 focus:outline-none"
                />
              </div>
              <div>
                <label className="block text-sm font-medium text-gray-300 mb-1.5">Last Name</label>
                <input
                  required
                  value={form.last_name}
                  onChange={(e) => update('last_name', e.target.value)}
                  className="w-full rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white focus:border-forge-500 focus:outline-none"
                />
              </div>
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-300 mb-1.5">Email</label>
              <input
                type="email"
                required
                value={form.email}
                onChange={(e) => update('email', e.target.value)}
                className="w-full rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white focus:border-forge-500 focus:outline-none"
              />
            </div>
            <div>
              <label className="block text-sm font-medium text-gray-300 mb-1.5">Password</label>
              <input
                type="password"
                required
                minLength={8}
                value={form.password}
                onChange={(e) => update('password', e.target.value)}
                className="w-full rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white focus:border-forge-500 focus:outline-none"
              />
            </div>
          </div>
          <button
            type="submit"
            disabled={mutation.isPending}
            className="mt-6 w-full rounded-lg bg-forge-500 py-3 font-medium text-white hover:bg-forge-600 disabled:opacity-50 transition"
          >
            {mutation.isPending ? 'Creating account...' : 'Create Account'}
          </button>
          <p className="mt-6 text-center text-sm text-gray-400">
            Already have an account?{' '}
            <Link to="/login" className="text-forge-400 hover:text-forge-300">
              Sign in
            </Link>
          </p>
        </form>
      </div>
    </div>
  )
}
