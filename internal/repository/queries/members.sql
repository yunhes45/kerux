-- name: UpsertMember :execrows
insert into members (member_id, username, email, realname, mobile, profile_img_path, profile_img_save_name, version)
values ($1, $2, $3, $4, $5, $6, $7, $8)
    on conflict (member_id) do update
       set username              = excluded.username,
       email                 = excluded.email,
       realname              = excluded.realname,
       mobile                = excluded.mobile,
       profile_img_path      = excluded.profile_img_path,
       profile_img_save_name = excluded.profile_img_save_name,
       version               = excluded.version,
       updated_at            = now()
   where members.version < excluded.version;

-- name: DeleteMember :exec
delete from members where member_id = $1;