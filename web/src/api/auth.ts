import { accountApi } from '@/lib/api'

export type LoginResult = {
    accessToken: string
}

export async function requestLogin(identifier: string, password: string): Promise<LoginResult> {
    const { data } = await accountApi.post<LoginResult>('/api/v1/auth/login', { identifier, password })

    return data
}

export async function requestLogout(): Promise<void> {
    await accountApi.post('/api/v1/auth/logout')
}
