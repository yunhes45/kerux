import { createContext } from 'react'

export type AuthContextValue = {
    memberId: number | null
    ready: boolean
    login: (identifier: string, password: string) => Promise<void>
    logout: () => Promise<void>
}

export const AuthContext = createContext<AuthContextValue | null>(null)