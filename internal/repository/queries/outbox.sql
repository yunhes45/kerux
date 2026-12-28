-- name: InsertOutbox :exec
insert into outbox (topic, message_key, payload)
values ($1, $2, $3);