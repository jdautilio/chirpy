-- +goose Up
alter table users
add column hashed_password text;

update users
set hashed_password = 'unset'
where hashed_password is null;


-- +goose Down
alter table users
drop column hashed_password;
