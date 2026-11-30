import { SendHorizontal } from 'lucide-react'
import { useRef, useState, type KeyboardEvent, type SubmitEvent } from 'react'
import type { SendMessageRequest } from '@/api/message'
import { Button } from '@/components/ui/button'
import { Textarea } from '@/components/ui/textarea'

const MAX_LENGTH = 4000

type MessageInputProps = {
    sending: boolean
    failed: boolean
    onSend: (request: SendMessageRequest, onSent: () => void) => void
}

function MessageInput({ sending, failed, onSend }: MessageInputProps) {
    const [body, setBody] = useState('')
    const clientMsgIdRef = useRef<string | null>(null)

    const tooLong = [...body].length > MAX_LENGTH
    const canSend = body.trim() !== '' && !tooLong && !sending

    const submit = () => {
        if (!canSend) return

        clientMsgIdRef.current ??= crypto.randomUUID()

        onSend({ client_msg_id: clientMsgIdRef.current, body }, () => {
            clientMsgIdRef.current = null
            setBody('')
        })
    }

    const handleSubmit = (event: SubmitEvent<HTMLFormElement>) => {
        event.preventDefault()
        submit()
    }

    const handleKeyDown = (event: KeyboardEvent<HTMLTextAreaElement>) => {
        if (event.key === 'Enter' && !event.shiftKey && !event.nativeEvent.isComposing) {
            event.preventDefault()
            submit()
        }
    }

    return (
        <form onSubmit={handleSubmit} className="border-t p-3">
            <div className="flex items-end gap-2">
                <Textarea
                    rows={1}
                    placeholder="메시지 입력"
                    value={body}
                    onChange={(event) => {
                        setBody(event.target.value)
                        clientMsgIdRef.current = null
                    }}
                    onKeyDown={handleKeyDown}
                    className="max-h-32 min-h-9 resize-none"
                />
                <Button type="submit" size="icon" disabled={!canSend} aria-label="보내기">
                    <SendHorizontal />
                </Button>
            </div>
            {tooLong && <p className="pt-2 text-xs text-destructive">{MAX_LENGTH}자까지 보낼 수 있어요</p>}
            {failed && !tooLong && <p className="pt-2 text-xs text-destructive">보내지 못했어요. 다시 보내 주세요</p>}
        </form>
    )
}

export default MessageInput