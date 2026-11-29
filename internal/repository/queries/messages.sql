-- name: LockRoomForMember :one
select c.id
from conversations c
         join conversation_members m on m.conversation_id = c.id
where c.id = sqlc.arg(conversation_id)
  and m.member_id = sqlc.arg(member_id)
    for update of c;

-- name: FindMessageByClientMsgID :one
select conversation_id, seq, sender_id, client_msg_id, body, created_at
from messages
where conversation_id = $1
  and sender_id = $2
  and client_msg_id = $3;

-- name: AdvanceRoom :one
update conversations
set last_seq        = last_seq + 1,
    last_message_at = now()
where id = $1
    returning last_seq;

-- name: InsertMessage :one
insert into messages (conversation_id, seq, sender_id, client_msg_id, body)
values ($1, $2, $3, $4, $5)
    returning conversation_id, seq, sender_id, client_msg_id, body, created_at;

-- name: MarkReadUpTo :exec
update conversation_members
set last_read_seq = greatest(last_read_seq, sqlc.arg(seq))
where conversation_id = sqlc.arg(conversation_id)
  and member_id = sqlc.arg(member_id);