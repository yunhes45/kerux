-- name: InsertOutbox :exec
insert into outbox (topic, message_key, payload)
values ($1, $2, $3);

-- name: LockOutboxBatch :many
select id, topic, message_key, payload
from outbox
order by id
    limit sqlc.arg(batch_size)
for update skip locked;

-- name: DeleteOutbox :exec
delete from outbox
where id = any (sqlc.arg(ids)::bigint[]);