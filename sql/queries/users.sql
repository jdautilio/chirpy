-- name: CreateUser :one
insert into users (id, created_at, updated_at, email)
values (
  gen_random_uuid(),
  now(),
  now(),
  $1
)
returning *;

-- name: DeleteUsers :many
delete from users
returning *;
