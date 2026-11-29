import { api } from '@/lib/api'

export type Message = {
    conversation_id: number
    seq: number
    sender_id: number
    client_msg_id: string
    body: string
    created_at: string
}

export type MessagePage = {
    messages: Message[]
    has_more: boolean
}

export async function getMessages(roomId: number, before?: number): Promise<MessagePage> {
    const { data } = await api.get<MessagePage>(`/api/v1/rooms/${roomId}/messages`, {
        params: { before },
    })

    return data
}