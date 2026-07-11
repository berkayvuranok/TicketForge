import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { User, Bell, Save } from 'lucide-react'
import { userApi, notificationApi } from '../api'
import { getErrorMessage } from '../api/client'
import { useAuthStore } from '../store/authStore'

export function ProfilePage() {
  const user = useAuthStore((s) => s.user)
  const setUser = useAuthStore((s) => s.setUser)
  const queryClient = useQueryClient()

  const [form, setForm] = useState({
    first_name: user?.first_name || '',
    last_name: user?.last_name || '',
    phone: user?.phone || '',
  })
  const [passwordForm, setPasswordForm] = useState({ current_password: '', new_password: '' })
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')

  useQuery({
    queryKey: ['profile'],
    queryFn: () => userApi.getProfile().then((r) => {
      setUser(r.data.data!)
      return r.data
    }),
  })

  const { data: notifData } = useQuery({
    queryKey: ['notifications'],
    queryFn: () => notificationApi.list().then((r) => r.data),
  })

  const updateMutation = useMutation({
    mutationFn: () => userApi.updateProfile(form),
    onSuccess: (res) => {
      setUser(res.data.data!)
      setMessage('Profile updated successfully')
      setError('')
    },
    onError: (err) => setError(getErrorMessage(err)),
  })

  const passwordMutation = useMutation({
    mutationFn: () => userApi.changePassword(passwordForm),
    onSuccess: () => {
      setMessage('Password changed successfully')
      setPasswordForm({ current_password: '', new_password: '' })
    },
    onError: (err) => setError(getErrorMessage(err)),
  })

  const markAllRead = useMutation({
    mutationFn: () => notificationApi.markAllAsRead(),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ['notifications'] }),
  })

  const notifications = notifData?.data || []

  return (
    <div className="mx-auto max-w-4xl px-4 py-10 sm:px-6">
      <h1 className="text-3xl font-bold text-white mb-8">Profile</h1>

      {(message || error) && (
        <div className={`mb-6 rounded-lg px-4 py-3 text-sm ${error ? 'bg-red-500/10 text-red-400 border border-red-500/30' : 'bg-green-500/10 text-green-400 border border-green-500/30'}`}>
          {error || message}
        </div>
      )}

      <div className="grid gap-8 lg:grid-cols-2">
        <div className="rounded-2xl border border-surface-600 bg-surface-800 p-6">
          <div className="mb-6 flex items-center gap-3">
            <div className="flex h-12 w-12 items-center justify-center rounded-full bg-forge-500/20">
              <User className="h-6 w-6 text-forge-400" />
            </div>
            <div>
              <p className="font-medium text-white">{user?.full_name}</p>
              <p className="text-sm text-gray-400">{user?.email}</p>
            </div>
          </div>

          <h2 className="text-lg font-semibold text-white mb-4">Edit Profile</h2>
          <div className="space-y-4">
            <input
              value={form.first_name}
              onChange={(e) => setForm({ ...form, first_name: e.target.value })}
              placeholder="First name"
              className="w-full rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white focus:border-forge-500 focus:outline-none"
            />
            <input
              value={form.last_name}
              onChange={(e) => setForm({ ...form, last_name: e.target.value })}
              placeholder="Last name"
              className="w-full rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white focus:border-forge-500 focus:outline-none"
            />
            <input
              value={form.phone}
              onChange={(e) => setForm({ ...form, phone: e.target.value })}
              placeholder="Phone"
              className="w-full rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white focus:border-forge-500 focus:outline-none"
            />
            <button
              onClick={() => updateMutation.mutate()}
              disabled={updateMutation.isPending}
              className="flex items-center gap-2 rounded-lg bg-forge-500 px-4 py-2.5 text-sm font-medium text-white hover:bg-forge-600"
            >
              <Save className="h-4 w-4" />
              Save Changes
            </button>
          </div>

          <h2 className="mt-8 text-lg font-semibold text-white mb-4">Change Password</h2>
          <div className="space-y-4">
            <input
              type="password"
              value={passwordForm.current_password}
              onChange={(e) => setPasswordForm({ ...passwordForm, current_password: e.target.value })}
              placeholder="Current password"
              className="w-full rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white focus:border-forge-500 focus:outline-none"
            />
            <input
              type="password"
              value={passwordForm.new_password}
              onChange={(e) => setPasswordForm({ ...passwordForm, new_password: e.target.value })}
              placeholder="New password"
              className="w-full rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white focus:border-forge-500 focus:outline-none"
            />
            <button
              onClick={() => passwordMutation.mutate()}
              disabled={passwordMutation.isPending}
              className="rounded-lg border border-surface-500 px-4 py-2.5 text-sm text-gray-300 hover:bg-surface-700"
            >
              Update Password
            </button>
          </div>
        </div>

        <div className="rounded-2xl border border-surface-600 bg-surface-800 p-6">
          <div className="mb-4 flex items-center justify-between">
            <h2 className="flex items-center gap-2 text-lg font-semibold text-white">
              <Bell className="h-5 w-5 text-forge-500" />
              Notifications
            </h2>
            {notifications.length > 0 && (
              <button
                onClick={() => markAllRead.mutate()}
                className="text-xs text-forge-400 hover:text-forge-300"
              >
                Mark all read
              </button>
            )}
          </div>
          {notifications.length === 0 ? (
            <p className="text-sm text-gray-500">No notifications yet</p>
          ) : (
            <div className="space-y-3 max-h-96 overflow-y-auto">
              {notifications.map((n) => (
                <div key={n.id} className="rounded-lg border border-surface-600 bg-surface-700/50 p-4">
                  <p className="font-medium text-white text-sm">{n.title}</p>
                  <p className="mt-1 text-xs text-gray-400">{n.message}</p>
                </div>
              ))}
            </div>
          )}
        </div>
      </div>
    </div>
  )
}
