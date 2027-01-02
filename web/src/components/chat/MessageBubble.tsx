import type { Message } from '@/api/message'
import { cn } from '@/lib/utils'
import { Avatar, AvatarFallback } from '@/components/ui/avatar'

type MessageBubbleProps = {
    message: Message
    mine: boolean
    unreadCount: number
    senderName: string
    showSender: boolean
}

function formatTime(iso: string) {
    return new Date(iso).toLocaleTimeString('ko-KR', { hour: '2-digit', minute: '2-digit' })
}

function MessageBubble({ message, mine, unreadCount, senderName, showSender }: MessageBubbleProps) {
    return (
        <li className={cn('flex gap-2', mine && 'flex-row-reverse')}>
            {!mine && (
                <div className="w-8 shrink-0">
                    {showSender && (
                        <Avatar>
                            <AvatarFallback>{senderName.slice(0, 1)}</AvatarFallback>
                        </Avatar>
                    )}
                </div>
            )}

            <div className={cn('flex min-w-0 flex-1 flex-col gap-1', mine ? 'items-end' : 'items-start')}>
                {showSender && <span className="flex h-8 items-center text-xs text-muted-foreground">{senderName}</span>}

                <div className={cn('flex max-w-[75%] items-end gap-1.5', mine && 'flex-row-reverse')}>
                    <p
                        className={cn(
                            'min-w-0 whitespace-pre-wrap break-words rounded-2xl px-3 py-2 text-sm',
                            mine ? 'bg-primary text-primary-foreground' : 'bg-muted',
                        )}
                    >
                        {message.body}
                    </p>
                    <span className={cn('flex shrink-0 flex-col text-[11px] text-muted-foreground', mine && 'items-end')}>
                        {unreadCount > 0 && <span className="font-medium text-foreground">{unreadCount}</span>}
                        {formatTime(message.created_at)}
                    </span>
                </div>
            </div>
        </li>
    )
}

export default MessageBubble