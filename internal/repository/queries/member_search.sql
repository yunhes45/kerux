-- name: FindMemberByUsername :one
select member_id, username
from members
where username = $1
order by member_id desc
limit 1;