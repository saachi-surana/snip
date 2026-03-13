import { Outlet, NavLink, useNavigate } from 'react-router-dom'
import { clearToken } from '../api'

export default function Layout() {
  const navigate = useNavigate()

  function handleLogout() {
    clearToken()
    navigate('/login')
  }

  return (
    <div className="min-h-screen flex flex-col">
      <nav className="border-b border-gray-800 bg-gray-900/80 backdrop-blur sticky top-0 z-10">
        <div className="max-w-6xl mx-auto px-4 h-14 flex items-center gap-6">
          <span className="text-brand-500 font-bold text-lg tracking-tight">✂ snip</span>
          <div className="flex items-center gap-2 flex-1">
            <NavLink
              to="/dashboard"
              className={({ isActive }) =>
                `btn-ghost text-sm ${isActive ? 'text-white bg-gray-800' : ''}`
              }
            >
              Dashboard
            </NavLink>
            <NavLink
              to="/create"
              className={({ isActive }) =>
                `btn-ghost text-sm ${isActive ? 'text-white bg-gray-800' : ''}`
              }
            >
              + New Link
            </NavLink>
          </div>
          <button onClick={handleLogout} className="btn-ghost text-sm text-gray-400">
            Logout
          </button>
        </div>
      </nav>
      <main className="flex-1 max-w-6xl mx-auto w-full px-4 py-8">
        <Outlet />
      </main>
    </div>
  )
}
