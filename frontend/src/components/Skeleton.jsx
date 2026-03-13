export function SkeletonRow() {
  return (
    <tr className="border-b border-gray-800">
      {[...Array(7)].map((_, i) => (
        <td key={i} className="px-4 py-3">
          <div className="skeleton h-4 w-full rounded" />
        </td>
      ))}
    </tr>
  )
}

export function SkeletonCard({ className = '' }) {
  return (
    <div className={`card ${className}`}>
      <div className="skeleton h-6 w-24 mb-2" />
      <div className="skeleton h-10 w-16" />
    </div>
  )
}

export function SkeletonChart({ className = '' }) {
  return (
    <div className={`card ${className}`}>
      <div className="skeleton h-4 w-32 mb-4" />
      <div className="skeleton h-48 w-full" />
    </div>
  )
}
