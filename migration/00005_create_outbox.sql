-- +goose Up
create table outbox (
    id          bigint      generated always as identity primary key,
    topic       text        not null,
    message_key text        not null,
    payload     jsonb       not null,
    created_at  timestamptz not null default now()
);

-- +goose Down
drop table outbox;