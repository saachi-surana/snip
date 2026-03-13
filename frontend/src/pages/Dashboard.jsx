import { useState, useEffect, useCallback } from 'react'
import { Link } from 'react-router-dom'
import toast from 'react-hot-toast'
import { api } from '../api'
import { SkeletonRow } from '../components/Skeleton'

const SHORT_BASE = window.location.origin

function formatDate(iso) {
  if (!iso) return '—'
  return new Date(iso).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

function truncate(str, n = 45) {
  return str.length > n ? str.slice(0, n) + '…' : str
}

// ── QR Modal ─────────────────────────────────────────────────────────────────

function QRModal({ link, onClose }) {
  const [imgSrc, setImgSrc] = useState(null)
  const [loading, setLoading] = useState(true)
  const shortURL = `${SHORT_BASE}/${link.short_code}`

  useEffect(() => {
    let objectURL
    api.getQRBlob(link.short_code)
      .then((blob) => {
        objectURL = URL.createObjectURL(blob)
        setImgSrc(objectURL)
      })
      .catch((err) => toast.error(err.message))
      .finally(() => setLoading(false))

    return () => {
      if (objectURL) URL.revokeObjectURL(objectURL)
    }
  }, [link.short_code])

  function handleDownload() {
    const a = document.createElement('a')
    a.href = imgSrc
    a.download = `snip-qr-${link.short_code}.png`
    a.click()
  }

  function handleCopy() {
    navigator.clipboard.writeText(shortURL)
    toast.success('Copied to clipboard!')
  }

  // Close on backdrop click
  function handleBackdrop(e) {
    if (e.target === e.currentTarget) onClose()
  }

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/70 backdrop-blur-sm"
      onClick={handleBackdrop}
    >
      <div className="card w-80 flex flex-col items-center gap-4 relative">
        <button
          onClick={onClose}
          className="absolute top-3 right-3 text-gray-500 hover:text-gray-300"
          aria-label="Close"
        >
          <svg className="w-5 h-5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2} d="M6 18L18 6M6 6l12 12" />
          </svg>
        </button>

        <h2 className="text-base font-semibold">QR Code</h2>

        <div className="w-56 h-56 flex items-center justify-center bg-white rounded-lg p-2">
          {loading && <div className="skeleton w-full h-full rounded" />}
          {!loading && imgSrc && (
            <img src={imgSrc} alt={`QR code for /${link.short_code}`} className="w-full h-full" />
          )}
        </div>

        <p className="font-mono text-sm text-brand-500">{shortURL}</p>

        <div className="flex gap-2 w-full">
          <button onClick={handleCopy} className="btn-ghost flex-1 text-sm">
            Copy link
          </button>
          <button
            onClick={handleDownload}
            disabled={!imgSrc}
            className="btn-primary flex-1 text-sm"
          >
            Download
          </button>
        </div>
      </div>
    </div>
  )
}

// ── Dashboard ─────────────────────────────────────────────────────────────────

export default function Dashboard() {
  const [links, setLinks] = useState([])
  const [loading, setLoading] = useState(true)
  const [qrLink, setQrLink] = useState(null)

  const load = useCallback(async () => {
    try {
      const data = await api.listLinks()
      setLinks(data || [])
    } catch (err) {
      toast.error(err.message)
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => { load() }, [load])

  async function handleDelete(code) {
    if (!confirm(`Delete /${code}?`)) return
    try {
      await api.deleteLink(code)
      toast.success('Link deleted')
      setLinks((prev) => prev.filter((l) => l.short_code !== code))
    } catch (err) {
      toast.error(err.message)
    }
  }

  function handleCopy(code) {
    navigator.clipboard.writeText(`${SHORT_BASE}/${code}`)
    toast.success('Copied to clipboard!')
  }

  return (
    <>
      {qrLink && <QRModal link={qrLink} onClose={() => setQrLink(null)} />}

      <div>
        <div className="flex items-center justify-between mb-6">
          <div>
            <h1 className="text-2xl font-bold">My Links</h1>
            <p className="text-gray-400 text-sm mt-0.5">{links.length} links total</p>
          </div>
          <Link to="/create" className="btn-primary text-sm">
            + New Link
          </Link>
        </div>

        <div className="card p-0 overflow-hidden">
          <div className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="border-b border-gray-800 text-gray-400 text-left">
                  <th className="px-4 py-3 font-medium">Preview</th>
                  <th className="px-4 py-3 font-medium">Short URL</th>
                  <th className="px-4 py-3 font-medium">Title / URL</th>
                  <th className="px-4 py-3 font-medium text-right">Clicks</th>
                  <th className="px-4 py-3 font-medium">Created</th>
                  <th className="px-4 py-3 font-medium">Expires</th>
                  <th className="px-4 py-3 font-medium"></th>
                </tr>
              </thead>
              <tbody>
                {loading && [...Array(4)].map((_, i) => <SkeletonRow key={i} />)}
                {!loading && links.length === 0 && (
                  <tr>
                    <td colSpan={7} className="px-4 py-12 text-center text-gray-500">
                      No links yet.{' '}
                      <Link to="/create" className="text-brand-500 hover:underline">
                        Create your first one →
                      </Link>
                    </td>
                  </tr>
                )}
                {!loading && links.map((link) => (
                  <tr key={link.id} className="border-b border-gray-800 hover:bg-gray-800/30 transition-colors">

                    {/* Preview thumbnail */}
                    <td className="px-4 py-3">
                      {link.preview_image_url ? (
                        <img
                          src={link.preview_image_url}
                          alt=""
                          className="w-10 h-10 rounded object-cover bg-gray-800"
                          onError={(e) => { e.currentTarget.style.display = 'none' }}
                        />
                      ) : (
                        <div className="w-10 h-10 rounded bg-gray-800 flex items-center justify-center">
                          <svg className="w-4 h-4 text-gray-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={1.5}
                              d="M13.828 10.172a4 4 0 00-5.656 0l-4 4a4 4 0 105.656 5.656l1.102-1.101m-.758-4.899a4 4 0 005.656 0l4-4a4 4 0 00-5.656-5.656l-1.1 1.1" />
                          </svg>
                        </div>
                      )}
                    </td>

                    {/* Short code + copy */}
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-2">
                        <a
                          href={`/${link.short_code}`}
                          target="_blank"
                          rel="noopener noreferrer"
                          className="text-brand-500 hover:underline font-mono"
                        >
                          /{link.short_code}
                        </a>
                        <button
                          onClick={() => handleCopy(link.short_code)}
                          className="text-gray-500 hover:text-gray-300 transition-colors"
                          title="Copy URL"
                        >
                          <svg className="w-3.5 h-3.5" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                            <path strokeLinecap="round" strokeLinejoin="round" strokeWidth={2}
                              d="M8 16H6a2 2 0 01-2-2V6a2 2 0 012-2h8a2 2 0 012 2v2m-6 12h8a2 2 0 002-2v-8a2 2 0 00-2-2h-8a2 2 0 00-2 2v8a2 2 0 002 2z" />
                          </svg>
                        </button>
                      </div>
                    </td>

                    {/* Title (falls back to original URL) */}
                    <td className="px-4 py-3 text-gray-300 max-w-xs">
                      {link.preview_title ? (
                        <span title={link.original_url} className="cursor-default">
                          {truncate(link.preview_title, 50)}
                        </span>
                      ) : (
                        <span className="text-gray-400" title={link.original_url}>
                          {truncate(link.original_url)}
                        </span>
                      )}
                    </td>

                    <td className="px-4 py-3 text-right font-mono">{link.total_clicks}</td>
                    <td className="px-4 py-3 text-gray-400 whitespace-nowrap">{formatDate(link.created_at)}</td>
                    <td className="px-4 py-3 text-gray-400 whitespace-nowrap">{formatDate(link.expires_at)}</td>

                    {/* Actions */}
                    <td className="px-4 py-3">
                      <div className="flex items-center gap-2 justify-end">
                        <button
                          onClick={() => setQrLink(link)}
                          className="text-xs text-gray-400 hover:text-gray-200 underline"
                        >
                          QR
                        </button>
                        <Link
                          to={`/analytics/${link.short_code}`}
                          className="text-xs text-gray-400 hover:text-gray-200 underline"
                        >
                          Analytics
                        </Link>
                        <button onClick={() => handleDelete(link.short_code)} className="btn-danger">
                          Delete
                        </button>
                      </div>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </>
  )
}
