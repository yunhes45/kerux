-- +goose Up
create table messages (
      conversation_id bigint      not null references conversations (id) on delete cascade,
      seq             bigint      not null,
      sender_id       bigint      not null,
      client_msg_id   uuid        not null,
      body            text        not null check (char_length(body) between 1 and 4000),
      created_at      timestamptz not null default now(),
      primary key (conversation_id, seq),
      unique (conversation_id, sender_id, client_msg_id)
);

-- +goose Down
drop table messages;