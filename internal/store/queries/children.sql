-- name: ListChildren :many
select id, slug, name, initial, age, theme, opening_points, created_at
from children
order by id;

-- name: GetChildBySlug :one
select id, slug, name, initial, age, theme, opening_points, created_at
from children
where slug = $1;

-- name: LockChild :one
select id from children where id = $1 for update;

-- name: CreateChild :one
insert into children (slug, name, initial, age, theme, opening_points)
values ($1, $2, $3, $4, $5, $6)
returning id, slug, name, initial, age, theme, opening_points, created_at;

-- name: UpdateChild :one
update children
set name           = $2,
    initial        = $3,
    age            = $4,
    theme          = $5,
    opening_points = $6
where id = $1
returning id, slug, name, initial, age, theme, opening_points, created_at;

-- name: DeleteChild :exec
delete from children
where id = $1;

-- name: GetChildBalance :one
select (
    c.opening_points
    + coalesce((
        select sum(t.points)
        from task_assignments a
        join tasks t on t.id = a.task_id
        where a.child_id = c.id
          and a.completed_at is not null
    ), 0)
    - coalesce((
        select sum(r.cost)
        from redemptions r
        where r.child_id = c.id
    ), 0)
)::int as balance
from children c
where c.id = $1;
