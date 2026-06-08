-- name: GetConfig :one
select value
from config
where key = $1;

-- name: SetConfig :exec
insert into config (key, value)
values ($1, $2)
on conflict (key) do update
set value = excluded.value;
