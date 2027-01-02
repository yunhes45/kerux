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

-- name: ListParticipants :many
select cm.member_id,
       coalesce(m.username, '')::text as username,
       cm.last_read_seq
from conversation_members cm
         left join members m on m.member_id = cm.member_id
where cm.conversation_id = $1
order by cm.member_id;