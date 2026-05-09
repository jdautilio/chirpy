-- +goose Up
create index idx_users_email
on users (email);


-- +goose Down
drop index idx_users_email;
