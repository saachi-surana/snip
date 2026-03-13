import { useState, useEffect } from 'react'
import { useParams, Link } from 'react-router-dom'
import toast from 'react-hot-toast'
import {
  LineChart, Line, BarChart, Bar, XAxis, YAxis, CartesianGrid,
  Tooltip, ResponsiveContainer,
} from 'recharts'
import { api } from '../api'
import { SkeletonCard, SkeletonChart } from '../components/Skeleton'

function StatCard({ label, value, loading }) {
  if (loading) return <SkeletonCard />
  return (
    <div className="card">
      <p className="text-sm text-gray-400">{label}</p>
      <p className="text-3xl font-bold mt-1">{value}</p>
    </div>
  )
}

function formatDate(iso) {
  if (!iso) return '—'
  return new Date(iso).toLocaleDateString('en-US', { month: 'short', day: 'numeric', year: 'numeric' })
}

const tooltipStyle = {
  contentStyle: { background: '#1e293b', border: '1px solid #334155', borderRadius: 8 },
  itemStyle: { color: '#e2e8f0' },
  labelStyle: { color: '#94a3b8' },
}

export default function Analytics() {
  const { code } = useParams()
  const [data, setData] = useState(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    api.getAnalytics(code)
      .then(setData)
      .catch((err) => toast.error(err.message))
      .finally(() => setLoading(false))
  }, [code])

  return (
    <div>
      <div className="flex items-center gap-3 mb-6">
        <Link to="/dashboard" className="text-gray-400 hover:text-gray-200 text-sm">
          ← Dashboard
        </Link>
        <span className="text-gray-600">/</span>
        <h1 className="text-xl font-bold font-mono">/{code}</h1>
      </div>

      {/* Stat cards */}
      <div className="grid grid-cols-2 md:grid-cols-4 gap-4 mb-8">
        <StatCard label="Total Clicks" value={data?.total_clicks ?? 0} loading={loading} />
        <StatCard label="Clicks Today" value={data?.clicks_today ?? 0} loading={loading} />
        <StatCard label="Created" value={formatDate(data?.created_at)} loading={loading} />
        <StatCard label="Expires" value={formatDate(data?.expires_at)} loading={loading} />
      </div>

      {/* Time series */}
      {loading ? (
        <SkeletonChart className="mb-6" />
      ) : (
        <div className="card mb-6">
          <h2 className="text-sm font-medium text-gray-400 mb-4">Clicks — Last 30 Days</h2>
          {data?.time_series?.length > 0 ? (
            <ResponsiveContainer width="100%" height={220}>
              <LineChart data={data.time_series}>
                <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" />
                <XAxis dataKey="date" tick={{ fill: '#94a3b8', fontSize: 11 }} />
                <YAxis tick={{ fill: '#94a3b8', fontSize: 11 }} allowDecimals={false} />
                <Tooltip {...tooltipStyle} />
                <Line
                  type="monotone"
                  dataKey="count"
                  stroke="#0ea5e9"
                  strokeWidth={2}
                  dot={false}
                />
              </LineChart>
            </ResponsiveContainer>
          ) : (
            <p className="text-gray-500 text-sm text-center py-12">No click data yet</p>
          )}
        </div>
      )}

      {/* Bar charts */}
      <div className="grid md:grid-cols-2 gap-6">
        {loading ? (
          <>
            <SkeletonChart />
            <SkeletonChart />
          </>
        ) : (
          <>
            <div className="card">
              <h2 className="text-sm font-medium text-gray-400 mb-4">Top Referrers</h2>
              {data?.top_referrers?.length > 0 ? (
                <ResponsiveContainer width="100%" height={200}>
                  <BarChart data={data.top_referrers} layout="vertical">
                    <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" />
                    <XAxis type="number" tick={{ fill: '#94a3b8', fontSize: 11 }} allowDecimals={false} />
                    <YAxis type="category" dataKey="value" width={100}
                      tick={{ fill: '#94a3b8', fontSize: 11 }}
                      tickFormatter={(v) => v.length > 14 ? v.slice(0, 14) + '…' : v}
                    />
                    <Tooltip {...tooltipStyle} />
                    <Bar dataKey="count" fill="#0ea5e9" radius={[0, 4, 4, 0]} />
                  </BarChart>
                </ResponsiveContainer>
              ) : (
                <p className="text-gray-500 text-sm text-center py-12">No referrer data</p>
              )}
            </div>

            <div className="card">
              <h2 className="text-sm font-medium text-gray-400 mb-4">Top Countries</h2>
              {data?.top_countries?.length > 0 ? (
                <ResponsiveContainer width="100%" height={200}>
                  <BarChart data={data.top_countries} layout="vertical">
                    <CartesianGrid strokeDasharray="3 3" stroke="#1e293b" />
                    <XAxis type="number" tick={{ fill: '#94a3b8', fontSize: 11 }} allowDecimals={false} />
                    <YAxis type="category" dataKey="value" width={100}
                      tick={{ fill: '#94a3b8', fontSize: 11 }}
                    />
                    <Tooltip {...tooltipStyle} />
                    <Bar dataKey="count" fill="#8b5cf6" radius={[0, 4, 4, 0]} />
                  </BarChart>
                </ResponsiveContainer>
              ) : (
                <p className="text-gray-500 text-sm text-center py-12">No country data</p>
              )}
            </div>
          </>
        )}
      </div>
    </div>
  )
}
