-- name: LockReadState :one
select c.last_seq, m.last_read_seq
from conversation_members m
         join conversations c on c.id = m.conversation_id
where m.conversation_id = sqlc.arg(conversation_id)
  and m.member_id = sqlc.arg(member_id)
    for update of m;