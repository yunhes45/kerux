import type { Message } from '@/api/message'
import { API_BASE_URL } from '@/lib/config'
import { getAccessToken, refreshAccessToken } from '@/lib/token'

const MIN_DELAY = 1000
const MAX_DELAY = 30000
const POLICY_VIOLATION = 1008

type RealtimeHandlers = {
    onReady: () => void
    onMessage: (message: Message) => void
}

export function connectRealtime({ onReady, onMessage }: RealtimeHandlers): () => void {
    let socket: WebSocket | null = null
    let timer: number | undefined
    let delay = MIN_DELAY
    let needsRefresh = false
    let closed = false

    async function connect() {
        const token = needsRefresh ? await refreshAccessToken() : getAccessToken()
        if (closed) return
        if (!token) {
            needsRefresh = true
            retry()
            return
        }

        const ws = new WebSocket(`${API_BASE_URL.replace(/^http/, 'ws')}/api/v1/ws`)
        socket = ws

        ws.onopen = () => ws.send(JSON.stringify({ type: 'auth', token }))

        ws.onmessage = (event: MessageEvent<string>) => {
            const frame = JSON.parse(event.data)

            if (frame.type === 'ready') {
                delay = MIN_DELAY
                needsRefresh = false
                onReady()
            } else if (frame.type === 'message.created') {
                onMessage(frame)
            }
        }

        ws.onclose = (event) => {
            if (closed) return
            needsRefresh = event.code === POLICY_VIOLATION
            retry()
        }
    }

    function retry() {
        timer = window.setTimeout(connect, delay + Math.random() * delay)
        delay = Math.min(delay * 2, MAX_DELAY)
    }

    connect()

    return () => {
        closed = true
        window.clearTimeout(timer)
        socket?.close()
    }
}