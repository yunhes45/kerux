import axios, { type InternalAxiosRequestConfig } from 'axios'
import { ACCOUNT_BASE_URL, API_BASE_URL } from '@/lib/config'
import { getAccessToken, refreshAccessToken } from '@/lib/token'

declare module 'axios' {
    interface AxiosRequestConfig {
        skipAuthRefresh?: boolean
        retried?: boolean
    }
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
    const token = getAccessToken()
    if (token) {
        config.headers.set('Authorization', `Bearer ${token}`)
    }

    return config
}

api.interceptors.request.use(attachToken)
accountApi.interceptors.request.use(attachToken)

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