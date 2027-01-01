import { useQueryClient } from '@tanstack/react-query'
import { useEffect, useState, type ReactNode } from 'react'
import { requestLogin, requestLogout } from '@/api/auth'
import { AuthContext } from '@/auth/AuthContext'
import { refreshAccessToken, setAccessToken } from '@/lib/token'
import { memberIdFromToken } from '@/lib/jwt'

async function restoreSession(): Promise<number | null> {
  const token = await refreshAccessToken()
  if (!token) return null

  return memberIdFromToken(token)
}

type AuthProviderProps = {
  children: ReactNode
}

function AuthProvider({ children }: AuthProviderProps) {
  const queryClient = useQueryClient()
  const [memberId, setMember] = useState<number | null>(null)
  const [ready, setReady] = useState(false)

  useEffect(() => {
    let active = true

    restoreSession().then((restored) => {
      if (!active) return
      setMember(restored)
      setReady(true)
    })

    return () => {
      active = false
    }
  }, [])

  const login = async (identifier: string, password: string) => {
    const { accessToken } = await requestLogin(identifier, password)
    const id = memberIdFromToken(accessToken)
    if (id === null) throw new Error('잘못된 토큰이에요')

    setAccessToken(accessToken)
    queryClient.clear()
    setMember(id)
  }

  const logout = async () => {
    try {
      await requestLogout()
    } catch {
      // 서버 로그아웃이 실패해도 이 기기에서는 로그아웃한다
    }

    setAccessToken(null)
    queryClient.clear()
    setMember(null)
  }

  return (
    <AuthContext.Provider value={{ memberId, ready, login, logout }}>{children}</AuthContext.Provider>
  )
}

export default AuthProvider
