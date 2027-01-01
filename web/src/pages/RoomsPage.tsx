import { useState } from 'react'
import type { Room } from '@/api/room'
import { useAuth } from '@/auth/useAuth'
import ChatPanel from '@/components/chat/ChatPanel'
import RoomCreateForm from '@/components/room/RoomCreateForm'
import RoomList from '@/components/room/RoomList'
import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'
import { useRealtimeMessages } from '@/realtime/useRealtimeMessages'

function RoomsPage() {
    const { memberId, logout } = useAuth()
    const [selectedRoom, setSelectedRoom] = useState<Room | null>(null)
    useRealtimeMessages()

    return (
        <main className="flex h-full">
            <aside
                className={cn(
                    'w-full flex-col md:flex md:w-80 md:shrink-0 md:border-r',
                    selectedRoom === null ? 'flex' : 'hidden',
                )}
            >
                <header className="flex items-center justify-between border-b px-4 py-3">
                    <div>
                        <h1 className="text-lg font-semibold tracking-tight">Kerux</h1>
                        <p className="text-xs text-muted-foreground">내 번호 {memberId}</p>
                    </div>
                    <Button variant="ghost" size="sm" onClick={logout}>
                        나가기
                    </Button>
                </header>

                <RoomCreateForm />

                <div className="flex-1 overflow-y-auto">
                    <RoomList selectedRoomId={selectedRoom?.conversation_id ?? null} onSelect={setSelectedRoom} />
                </div>
            </aside>

            <section
                className={cn('min-w-0 flex-1 flex-col md:flex', selectedRoom === null ? 'hidden' : 'flex')}
            >
                {selectedRoom === null ? (
                    <p className="m-auto text-sm text-muted-foreground">대화를 선택해 주세요</p>
                ) : (
                    <ChatPanel
                        key={selectedRoom.conversation_id}
                        room={selectedRoom}
                        onBack={() => setSelectedRoom(null)}
                    />
                )}
            </section>
        </main>
    )
}

export default RoomsPage