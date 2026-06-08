-- name: ListRewards :many
select id, slug, title, emoji, cost, tag, active, sort
from rewards
where active
order by sort, id;

-- name: GetReward :one
select id, slug, title, emoji, cost, tag, active, sort
from rewards
where id = $1;

-- name: CreateReward :one
insert into rewards (slug, title, emoji, cost, tag, active, sort)
values ($1, $2, $3, $4, $5, $6, $7)
returning id, slug, title, emoji, cost, tag, active, sort;

-- name: UpdateReward :one
update rewards
set title  = $2,
    emoji  = $3,
    cost   = $4,
    tag    = $5,
    active = $6
where id = $1
returning id, slug, title, emoji, cost, tag, active, sort;

-- name: DeleteReward :exec
delete from rewards
where id = $1;
