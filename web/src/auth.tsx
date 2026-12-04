import { createContext, useCallback, useContext, useEffect, useMemo, useState, type ReactNode } from 'react'
import { api, setCsrfToken } from './api'
import type { Principal } from './types'

interface AuthContextValue {
  principal: Principal | null
  loading: boolean
  login: (username: string, password: string) => Promise<void>
  logout: () => Promise<void>
}

const AuthContext = createContext<AuthContextValue | null>(null)

export function AuthProvider({ children }: { children: ReactNode }) {
  const [principal, setPrincipal] = useState<Principal | null>(null)
  const [loading, setLoading] = useState(true)

  useEffect(() => {
    let active = true
    api.get('/auth/me')
      .then(async (response) => {
        if (!active) return
        setPrincipal(response.data.principal)
        try {
          const csrf = await api.get('/auth/csrf')
          if (active) setCsrfToken(csrf.data.csrfToken)
        } catch {
          // The next mutation will surface an expired session.
        }
      })
      .catch(() => {
        if (active) setPrincipal(null)
      })
      .finally(() => {
        if (active) setLoading(false)
      })
    return () => {
      active = false
    }
  }, [])

  const login = useCallback(async (username: string, password: string) => {
    const response = await api.post('/auth/login', { username, password })
    setCsrfToken(response.data.csrfToken)
    setPrincipal(response.data.principal)
  }, [])

  const logout = useCallback(async () => {
    try {
      await api.post('/auth/logout')
    } finally {
      setCsrfToken('')
      setPrincipal(null)
    }
  }, [])

  const value = useMemo(() => ({ principal, loading, login, logout }), [principal, loading, login, logout])
  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}

export function useAuth(): AuthContextValue {
  const context = useContext(AuthContext)
  if (!context) throw new Error('useAuth must be used inside AuthProvider')
  return context
}
