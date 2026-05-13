-- name: CreateUser :one
insert into users (id, created_at, updated_at, email, hashed_password)
values (
  gen_random_uuid(),
  now(),
  now(),
  $1,
  $2
)
returning *;

-- name: DeleteUsers :many
delete from users
returning *;


-- name: GetUserByID :one
select * from users
where id = $1;


-- name: GetUserByEmail :one
select * from users
where email = $1;
