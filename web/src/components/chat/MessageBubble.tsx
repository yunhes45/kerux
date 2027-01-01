import type { Message } from '@/api/message'
import { cn } from '@/lib/utils'

type MessageBubbleProps = {
    message: Message
    mine: boolean
    unreadCount: number
}

function formatTime(iso: string) {
    return new Date(iso).toLocaleTimeString('ko-KR', { hour: '2-digit', minute: '2-digit' })
}

function MessageBubble({ message, mine, unreadCount }: MessageBubbleProps) {
    return (
        <li className={cn('flex items-end gap-1.5', mine && 'flex-row-reverse')}>
            <p
                className={cn(
                    'max-w-[70%] whitespace-pre-wrap break-words rounded-2xl px-3 py-2 text-sm',
                    mine ? 'bg-primary text-primary-foreground' : 'bg-muted',
                )}
            >
                {message.body}
            </p>
            <span className={cn('flex shrink-0 flex-col text-[11px] text-muted-foreground', mine && 'items-end')}>
                {unreadCount > 0 && <span className="font-medium text-foreground">{unreadCount}</span>}
                {formatTime(message.created_at)}
            </span>
        </li>
    )
}

export default MessageBubble