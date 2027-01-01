import axios from 'axios'
import { ACCOUNT_BASE_URL } from '@/lib/config'

let accessToken: string | null = null
let refreshing: Promise<string | null> | null = null

export function getAccessToken() {
    return accessToken
}

export function setAccessToken(token: string | null) {
    accessToken = token
}

async function requestNewAccessToken(): Promise<string | null> {
    try {
        const { data } = await axios.post<{ accessToken: string }>('/api/v1/auth/refresh', undefined, {
            baseURL: ACCOUNT_BASE_URL,
            withCredentials: true,
        })
        setAccessToken(data.accessToken)

        return data.accessToken
    } catch {
        setAccessToken(null)

        return null
    }
}

export function refreshAccessToken(): Promise<string | null> {
    refreshing ??= requestNewAccessToken().finally(() => {
        refreshing = null
    })

    return refreshing
}
