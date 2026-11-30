-- name: FindMembersByUsername :many
select member_id, username
from members
where username = $1;