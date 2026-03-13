import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import toast from 'react-hot-toast'
import { api } from '../api'

export default function Create() {
  const navigate = useNavigate()
  const [form, setForm] = useState({
    original_url: '',
    custom_alias: '',
    expires_at: '',
  })
  const [loading, setLoading] = useState(false)

  function handleChange(e) {
    setForm((prev) => ({ ...prev, [e.target.name]: e.target.value }))
  }

  async function handleSubmit(e) {
    e.preventDefault()
    setLoading(true)

    const payload = { original_url: form.original_url }
    if (form.custom_alias.trim()) payload.custom_alias = form.custom_alias.trim()
    if (form.expires_at) payload.expires_at = new Date(form.expires_at).toISOString()

    try {
      const link = await api.createLink(payload)
      toast.success(`Created /${link.short_code}`)
      navigate('/dashboard')
    } catch (err) {
      toast.error(err.message)
    } finally {
      setLoading(false)
    }
  }

  return (
    <div className="max-w-xl mx-auto">
      <h1 className="text-2xl font-bold mb-6">Create New Link</h1>

      <form onSubmit={handleSubmit} className="card space-y-5">
        <div>
          <label className="label">Destination URL *</label>
          <input
            type="url"
            name="original_url"
            className="input"
            placeholder="https://example.com/very/long/url"
            value={form.original_url}
            onChange={handleChange}
            required
          />
        </div>

        <div>
          <label className="label">
            Custom Alias{' '}
            <span className="text-gray-500 font-normal">(optional)</span>
          </label>
          <div className="flex items-center gap-0">
            <span className="bg-gray-700 border border-gray-700 border-r-0 rounded-l-lg px-3 py-2 text-gray-400 text-sm whitespace-nowrap">
              snip.io/
            </span>
            <input
              type="text"
              name="custom_alias"
              className="input rounded-l-none"
              placeholder="my-brand"
              value={form.custom_alias}
              onChange={handleChange}
              pattern="[a-zA-Z0-9_-]+"
              title="Only letters, numbers, hyphens, and underscores"
            />
          </div>
          <p className="text-xs text-gray-500 mt-1">
            Leave blank for a random 6-character code
          </p>
        </div>

        <div>
          <label className="label">
            Expiry Date{' '}
            <span className="text-gray-500 font-normal">(optional)</span>
          </label>
          <input
            type="datetime-local"
            name="expires_at"
            className="input"
            value={form.expires_at}
            onChange={handleChange}
            min={new Date().toISOString().slice(0, 16)}
          />
        </div>

        <div className="flex gap-3 pt-2">
          <button type="submit" className="btn-primary flex-1" disabled={loading}>
            {loading ? 'Creating…' : 'Create Short Link'}
          </button>
          <button
            type="button"
            className="btn-ghost"
            onClick={() => navigate('/dashboard')}
          >
            Cancel
          </button>
        </div>
      </form>
    </div>
  )
}
