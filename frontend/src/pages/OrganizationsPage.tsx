import { useState } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { Building2, Plus } from 'lucide-react'
import { organizationApi } from '../api'
import { getErrorMessage } from '../api/client'
import { LoadingSpinner, EmptyState } from '../components/ui'

export function OrganizationsPage() {
  const [showForm, setShowForm] = useState(false)
  const [form, setForm] = useState({ name: '', slug: '', description: '' })
  const [error, setError] = useState('')
  const queryClient = useQueryClient()

  const { data, isLoading } = useQuery({
    queryKey: ['organizations'],
    queryFn: () => organizationApi.list().then((r) => r.data),
  })

  const createMutation = useMutation({
    mutationFn: () => organizationApi.create(form),
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['organizations'] })
      setShowForm(false)
      setForm({ name: '', slug: '', description: '' })
    },
    onError: (err) => setError(getErrorMessage(err)),
  })

  const orgs = data?.data || []

  return (
    <div className="mx-auto max-w-4xl px-4 py-10 sm:px-6">
      <div className="mb-8 flex items-center justify-between">
        <div>
          <h1 className="text-3xl font-bold text-white">Organizations</h1>
          <p className="mt-2 text-gray-400">Manage your event organizing teams</p>
        </div>
        <button
          onClick={() => setShowForm(!showForm)}
          className="flex items-center gap-2 rounded-lg bg-forge-500 px-4 py-2.5 text-sm font-medium text-white hover:bg-forge-600"
        >
          <Plus className="h-4 w-4" />
          New Organization
        </button>
      </div>

      {showForm && (
        <div className="mb-8 rounded-2xl border border-surface-600 bg-surface-800 p-6">
          {error && <p className="mb-4 text-sm text-red-400">{error}</p>}
          <div className="grid gap-4 sm:grid-cols-2">
            <input
              placeholder="Organization name"
              value={form.name}
              onChange={(e) => setForm({ ...form, name: e.target.value })}
              className="rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white focus:border-forge-500 focus:outline-none"
            />
            <input
              placeholder="slug (e.g. my-events)"
              value={form.slug}
              onChange={(e) => setForm({ ...form, slug: e.target.value.toLowerCase().replace(/[^a-z0-9]/g, '') })}
              className="rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white focus:border-forge-500 focus:outline-none"
            />
          </div>
          <textarea
            placeholder="Description (optional)"
            value={form.description}
            onChange={(e) => setForm({ ...form, description: e.target.value })}
            className="mt-4 w-full rounded-lg border border-surface-500 bg-surface-700 px-4 py-2.5 text-white focus:border-forge-500 focus:outline-none"
            rows={2}
          />
          <button
            onClick={() => createMutation.mutate()}
            disabled={createMutation.isPending || !form.name || !form.slug}
            className="mt-4 rounded-lg bg-forge-500 px-6 py-2.5 text-sm font-medium text-white hover:bg-forge-600 disabled:opacity-50"
          >
            Create Organization
          </button>
        </div>
      )}

      {isLoading ? (
        <LoadingSpinner />
      ) : orgs.length === 0 ? (
        <EmptyState title="No organizations" description="Create one to start organizing events." />
      ) : (
        <div className="grid gap-4 sm:grid-cols-2">
          {orgs.map((org) => (
            <div key={org.id} className="rounded-xl border border-surface-600 bg-surface-800 p-6">
              <div className="flex items-center gap-3">
                <div className="flex h-10 w-10 items-center justify-center rounded-lg bg-forge-500/20">
                  <Building2 className="h-5 w-5 text-forge-400" />
                </div>
                <div>
                  <p className="font-medium text-white">{org.name}</p>
                  <p className="text-sm text-gray-500">/{org.slug}</p>
                </div>
              </div>
            </div>
          ))}
        </div>
      )}
    </div>
  )
}
