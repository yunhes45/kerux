-- name: ListRoomsByMember :many
select c.id,
       c.type,
       c.last_seq,
       c.last_message_at,
       m.last_read_seq
from conversation_members m
         join conversations c on c.id = m.conversation_id
where m.member_id = $1
order by c.last_message_at desc nulls last, c.id desc;

-- name: ListRoomMembers :many
select conversation_id, member_id
from conversation_members
where conversation_id = any (sqlc.arg(conversation_ids)::bigint[]);