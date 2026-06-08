-- name: ListScheduleRules :many
select id, child_id, task_id, weekday
from schedule_rules
order by child_id, weekday, task_id;

-- name: GetScheduleRule :one
select id, child_id, task_id, weekday
from schedule_rules
where child_id = $1
  and task_id = $2
  and weekday = $3;

-- name: AddScheduleRule :exec
insert into schedule_rules (child_id, task_id, weekday)
values ($1, $2, $3)
on conflict (child_id, task_id, weekday) do nothing;

-- name: RemoveScheduleRule :exec
delete from schedule_rules
where child_id = $1
  and task_id = $2
  and weekday = $3;

-- name: ListChildScheduleForWeekday :many
select sr.task_id, sr.weekday
from schedule_rules sr
join tasks t on t.id = sr.task_id
where sr.child_id = $1
  and sr.weekday = $2
  and t.active
order by t.sort, sr.task_id;

-- name: ListActiveScheduleForChild :many
select sr.task_id, sr.weekday
from schedule_rules sr
join tasks t on t.id = sr.task_id
where sr.child_id = $1
  and t.active
order by sr.weekday, t.sort, sr.task_id;
