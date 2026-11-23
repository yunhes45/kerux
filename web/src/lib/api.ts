import axios, { type InternalAxiosRequestConfig } from 'axios'

declare module 'axios' {
    interface AxiosRequestConfig {
        skipAuthRefresh?: boolean
        retried?: boolean
    }
}

const API_BASE_URL = import.meta.env.VITE_API_BASE ?? 'http://localhost:8081'
const ACCOUNT_BASE_URL = import.meta.env.VITE_ACCOUNT_BASE ?? 'http://localhost:8080'

let accessToken: string | null = null

export function setAccessToken(token: string | null) {
    accessToken = token
}

export const api = axios.create({
    baseURL: API_BASE_URL,
    withCredentials: true,
})

export const accountApi = axios.create({
    baseURL: ACCOUNT_BASE_URL,
    withCredentials: true,
})

function attachToken(config: InternalAxiosRequestConfig) {
    if (accessToken) {
        config.headers.set('Authorization', `Bearer ${accessToken}`)
    }

    return config
}

api.interceptors.request.use(attachToken)
accountApi.interceptors.request.use(attachToken)

let refreshing: Promise<string | null> | null = null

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

api.interceptors.response.use(
    (response) => response,
    async (error: unknown) => {
        if (!axios.isAxiosError(error)) return Promise.reject(error)

        const config = error.config

        if (error.response?.status !== 401 || !config || config.retried || config.skipAuthRefresh) {
            return Promise.reject(error)
        }

        config.retried = true
        const token = await refreshAccessToken()
        if (!token) return Promise.reject(error)

        return api(config)
    },
)

export function getErrorStatus(error: unknown): number | undefined {
    return axios.isAxiosError(error) ? error.response?.status : undefined
}

export function getErrorMessage(error: unknown, fallback = '요청에 실패했어요'): string {
    if (axios.isAxiosError(error)) {
        const data: unknown = error.response?.data
        if (typeof data === 'string' && data !== '') return data
    }
    return fallback
}

export function getFieldErrors(error: unknown): Record<string, string> | null {
    if (!axios.isAxiosError(error) || error.response?.status !== 400) return null

    const data: unknown = error.response.data
    if (typeof data !== 'object' || data === null) return null

    return data as Record<string, string>
}