import { useQueryClient } from '@tanstack/react-query'
import { useEffect } from 'react'
import type { MessagePage } from '@/api/message'
import { useAuth } from '@/auth/useAuth'
import { connectRealtime } from '@/realtime/connectRealtime'

export function useRealtimeMessages() {
    const { memberId } = useAuth()
    const queryClient = useQueryClient()

    useEffect(() => {
        return connectRealtime({
            onReady: () => {
                queryClient.invalidateQueries({ queryKey: ['messages', memberId] })
                queryClient.invalidateQueries({ queryKey: ['rooms', memberId] })
            },
            onMessage: (message) => {
                const key = ['messages', memberId, message.conversation_id]

                queryClient.setQueryData<MessagePage>(key, (page) => {
                    if (!page || page.messages.some((m) => m.seq === message.seq)) return page

                    const messages = [...page.messages, message].sort((a, b) => a.seq - b.seq)
                    return { ...page, messages }
                })
                queryClient.invalidateQueries({ queryKey: ['rooms', memberId] })
            },
            onReadUpdated: ({ conversation_id, member_id, last_read_seq }) => {
                const key = ['messages', memberId, conversation_id]

                queryClient.setQueryData<MessagePage>(key, (page) => {
                    if (!page) return page

                    const previous = page.reads.find((r) => r.member_id === member_id)?.last_read_seq ?? 0
                    const others = page.reads.filter((r) => r.member_id !== member_id)

                    return {
                        ...page,
                        reads: [...others, { member_id, last_read_seq: Math.max(previous, last_read_seq) }],
                    }
                })

                if (member_id === memberId) {
                    queryClient.invalidateQueries({ queryKey: ['rooms', memberId] })
                }
            },
        })
    }, [memberId, queryClient])
}