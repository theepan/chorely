-- name: GetTodayAssignments :many
select
    a.id           as id,
    t.title        as title,
    t.emoji        as emoji,
    t.points       as points,
    a.completed_at as completed_at
from task_assignments a
join tasks t on t.id = a.task_id
where a.child_id = $1
  and a.due_date = $2
order by t.sort, t.title, a.id;

-- name: GetAssignment :one
select
    a.id,
    a.child_id,
    a.task_id,
    a.due_date,
    a.completed_at,
    t.points as points
from task_assignments a
join tasks t on t.id = a.task_id
where a.id = $1;

-- name: MarkAssignmentComplete :exec
update task_assignments
set completed_at = now()
where id = $1
  and completed_at is null;

-- name: MarkAssignmentIncomplete :exec
update task_assignments
set completed_at = null
where id = $1;

-- name: GetCalendarCounts :many
select
    due_date,
    count(*)                                            as total,
    count(*) filter (where completed_at is not null)    as done
from task_assignments
where child_id = sqlc.arg(child_id)
  and due_date >= sqlc.arg(month_start)
  and due_date < sqlc.arg(month_end)
group by due_date
order by due_date;

-- name: GetDayDetail :many
select
    t.title                              as title,
    t.emoji                              as emoji,
    (a.completed_at is not null)::bool   as completed
from task_assignments a
join tasks t on t.id = a.task_id
where a.child_id = $1
  and a.due_date = $2
order by t.sort, t.title, a.id;

-- name: CreateAssignment :exec
insert into task_assignments (task_id, child_id, due_date)
values ($1, $2, $3)
on conflict (task_id, child_id, due_date) do nothing;

-- name: CreateAssignmentReturning :execrows
insert into task_assignments (task_id, child_id, due_date)
values ($1, $2, $3)
on conflict (task_id, child_id, due_date) do nothing;

-- name: PruneOrphanedFutureAssignments :execrows
delete from task_assignments a
where a.child_id = $1
  and a.due_date >= $2
  and a.completed_at is null
  and not exists (
    select 1 from schedule_rules r
    where r.child_id = a.child_id
      and r.task_id = a.task_id
      and r.weekday = extract(dow from a.due_date)::smallint
  );
