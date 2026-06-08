-- name: CreateRedemption :exec
insert into redemptions (child_id, reward_id, cost)
values ($1, $2, $3);
