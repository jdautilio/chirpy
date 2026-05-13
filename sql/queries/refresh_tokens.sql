-- name: CreateRefreshToken :one
insert into refresh_tokens
(token, created_at, updated_at, user_id, expires_at, revoked_at)
values
($1, now(), now(), $2, $3, null)
returning *;


-- name: FindRefreshTokenByToken :one
select * from refresh_tokens
where token = $1;


-- name: UpdateRefreshToken :exec
update refresh_tokens
set token = $2, updated_at = now()
where token = $1;


-- name: DeleteRefreshTokens :exec
delete from refresh_tokens;
