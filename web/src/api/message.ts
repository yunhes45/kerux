import { api } from '@/lib/api'

export type Message = {
    conversation_id: number
    seq: number
    sender_id: number
    client_msg_id: string
    body: string
    created_at: string
}

export type Participant = {
    member_id: number
    username?: string
    last_read_seq: number
}

export type MessagePage = {
    messages: Message[]
    has_more: boolean
    members: Participant[]
}

export type SendMessageRequest = {
    client_msg_id: string
    body: string
}

export async function sendMessage(roomId: number, request: SendMessageRequest): Promise<Message> {
    const { data } = await api.post<Message>(`/api/v1/rooms/${roomId}/messages`, request)

    return data
}

export async function getMessages(roomId: number, before?: number): Promise<MessagePage> {
    const { data } = await api.get<MessagePage>(`/api/v1/rooms/${roomId}/messages`, {
        params: { before },
    })

    return data
}

export async function markRead(roomId: number, seq: number): Promise<void> {
    await api.post(`/api/v1/rooms/${roomId}/read`, { seq })
}