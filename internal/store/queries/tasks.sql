-- name: ListTasks :many
select id, slug, title, emoji, points, active, sort, created_at
from tasks
order by sort, id;

-- name: GetTask :one
select id, slug, title, emoji, points, active, sort, created_at
from tasks
where id = $1;

-- name: CreateTask :one
insert into tasks (slug, title, emoji, points, active, sort)
values ($1, $2, $3, $4, $5, $6)
returning id, slug, title, emoji, points, active, sort, created_at;

-- name: UpdateTask :one
update tasks
set title  = $2,
    emoji  = $3,
    points = $4,
    active = $5
where id = $1
returning id, slug, title, emoji, points, active, sort, created_at;

-- name: DeleteTask :exec
delete from tasks
where id = $1;
