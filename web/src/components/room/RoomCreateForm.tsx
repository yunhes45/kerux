import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState, type SubmitEvent } from 'react'
import { searchMember } from '@/api/member'
import { createRoom } from '@/api/room'
import { useAuth } from '@/auth/useAuth'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { getErrorStatus } from '@/lib/api'

class SelfChatError extends Error {}

function toMessage(error: unknown): string {
    if (error instanceof SelfChatError) return '자기 자신과는 대화를 시작할 수 없어요'
    if (getErrorStatus(error) === 404) return '해당 아이디의 회원을 찾을 수 없어요'

    return '대화를 시작하지 못했어요'
}

function RoomCreateForm() {
    const { memberId } = useAuth()
    const queryClient = useQueryClient()
    const [username, setUsername] = useState('')

    const mutation = useMutation({
        mutationFn: async (target: string) => {
            const member = await searchMember(target)
            if (member.member_id === memberId) throw new SelfChatError()

            return createRoom(member.member_id)
        },
        onSuccess: () => {
            setUsername('')
            queryClient.invalidateQueries({ queryKey: ['rooms', memberId] })
        },
    })

    const handleSubmit = (event: SubmitEvent<HTMLFormElement>) => {
        event.preventDefault()
        const target = username.trim()
        if (target !== '') mutation.mutate(target)
    }

    return (
        <div className="border-b p-3">
            <form onSubmit={handleSubmit} className="flex gap-2">
                <Input
                    placeholder="상대 아이디로 대화 시작"
                    value={username}
                    onChange={(event) => setUsername(event.target.value)}
                />
                <Button type="submit" disabled={mutation.isPending}>
                    시작
                </Button>
            </form>
            {mutation.isError && <p className="pt-2 text-sm text-destructive">{toMessage(mutation.error)}</p>}
        </div>
    )
}

export default RoomCreateForm