import { accountApi, api } from '@/lib/api'

export type RegisterRequest = {
    email: string,
    username: string,
    realname: string,
    mobile: string,
    password: string
}

export async function register(request: RegisterRequest): Promise<void> {
    await accountApi.post('/api/v1/members', request)
}

export type MemberSearchResult = {
    member_id: number,
    username: string
}

export async function searchMember(username: string): Promise<MemberSearchResult> {
    const { data } = await api.get<MemberSearchResult>('/api/v1/members/search', {
        params: { username },
    })

    return data
}