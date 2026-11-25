-- +goose Up
create table members (
     member_id             bigint      primary key,
     username              text        not null,
     email                 text        not null,
     realname              text        not null,
     mobile                text        not null,
     profile_img_path      text,
     profile_img_save_name text,
     version               bigint      not null,
     updated_at            timestamptz not null default now()
);

create index members_username_idx on members (username);

-- +goose Down
drop table members;