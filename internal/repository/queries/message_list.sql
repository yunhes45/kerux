-- name: IsRoomMember :one
select exists (
    select 1
    from conversation_members
    where conversation_id = $1
      and member_id = $2
);

-- name: ListMessagesBefore :many
select conversation_id, seq, sender_id, client_msg_id, body, created_at
from messages
where conversation_id = sqlc.arg(conversation_id)
  and seq < sqlc.arg(before_seq)
order by seq desc
    limit sqlc.arg(page_size);

-- name: ListReadPositions :many
select member_id, last_read_seq
from conversation_members
where conversation_id = $1
order by member_id;