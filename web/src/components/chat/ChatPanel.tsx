import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { ChevronLeft } from 'lucide-react'
import { useEffect, useRef } from 'react'
import { getMessages, markRead, sendMessage, type MessagePage, type SendMessageRequest } from '@/api/message'
import type { Room } from '@/api/room'
import { useAuth } from '@/auth/useAuth'
import MessageBubble from '@/components/chat/MessageBubble'
import MessageInput from '@/components/chat/MessageInput'
import { Button } from '@/components/ui/button'
import { Skeleton } from '@/components/ui/skeleton'

type ChatPanelProps = {
    room: Room
    onBack: () => void
}

function ChatPanel({ room, onBack }: ChatPanelProps) {
    const { memberId } = useAuth()
    const queryClient = useQueryClient()
    const bottomRef = useRef<HTMLDivElement>(null)
    const messagesKey = ['messages', memberId, room.conversation_id]

    const { data, error, isPending, refetch } = useQuery({
        queryKey: messagesKey,
        queryFn: () => getMessages(room.conversation_id),
        refetchOnWindowFocus: false,
    })

    const send = useMutation({
        mutationFn: (request: SendMessageRequest) => sendMessage(room.conversation_id, request),
        onSuccess: (message) => {
            queryClient.setQueryData<MessagePage>(messagesKey, (page) => {
                if (!page || page.messages.some((m) => m.seq === message.seq)) return page
                return { ...page, messages: [...page.messages, message] }
            })
            queryClient.invalidateQueries({ queryKey: ['rooms', memberId] })
        },
    })

    useEffect(() => {
        bottomRef.current?.scrollIntoView()
    }, [data])

    const lastSeq = data?.messages.at(-1)?.seq

    useEffect(() => {
        if (lastSeq === undefined) return

        const report = () => {
            if (document.visibilityState !== 'visible') return

            markRead(room.conversation_id, lastSeq)
                .then(() => queryClient.invalidateQueries({ queryKey: ['rooms', memberId] }))
                .catch(() => {})
        }

        report()
        document.addEventListener('visibilitychange', report)
        return () => document.removeEventListener('visibilitychange', report)
    }, [lastSeq, room.conversation_id, memberId, queryClient])

    return (
        <div className="flex h-full flex-col">
            <header className="flex items-center gap-1 border-b px-2 py-2 md:px-4 md:py-3">
                <Button variant="ghost" size="icon-sm" className="md:hidden" onClick={onBack} aria-label="뒤로">
                    <ChevronLeft />
                </Button>
                <h2 className="text-sm font-medium">{room.peer_username ?? `상대 ${room.peer_id}`}</h2>
            </header>

            <div className="flex-1 overflow-y-auto p-4">
                {isPending && (
                    <div className="flex flex-col gap-3">
                        <Skeleton className="h-9 w-48" />
                        <Skeleton className="ml-auto h-9 w-40" />
                    </div>
                )}

                {error && (
                    <div className="flex flex-col items-center gap-3 py-10 text-sm text-muted-foreground">
                        <p>메시지를 불러오지 못했어요.</p>
                        <Button size="sm" variant="outline" onClick={() => refetch()}>
                            다시 시도
                        </Button>
                    </div>
                )}

                {data && data.messages.length === 0 && (
                    <p className="py-10 text-center text-sm text-muted-foreground">첫 메시지를 보내 보세요.</p>
                )}

                {data && data.messages.length > 0 && (
                    <ul className="flex flex-col gap-2">
                        {data.messages.map((message, index) => {
                            const mine = message.sender_id === memberId
                            const unreadCount = mine
                                ? data.members.filter((m) => m.member_id !== memberId && m.last_read_seq < message.seq).length
                                : 0
                            const showSender = !mine && data.messages[index - 1]?.sender_id !== message.sender_id

                            return (
                                <MessageBubble
                                    key={message.seq}
                                    message={message}
                                    mine={mine}
                                    unreadCount={unreadCount}
                                    senderName={
                                        data.members.find((m) => m.member_id === message.sender_id)?.username ??
                                        `상대 ${message.sender_id}`
                                    }
                                    showSender={showSender}
                                />
                            )
                        })}
                    </ul>
                )}

                <div ref={bottomRef} />
            </div>

            <MessageInput
                sending={send.isPending}
                failed={send.isError}
                onSend={(request, onSent) => send.mutate(request, { onSuccess: onSent })}
            />
        </div>
    )
}

export default ChatPanel