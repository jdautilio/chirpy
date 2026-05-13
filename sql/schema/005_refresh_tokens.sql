-- +goose Up
create table refresh_tokens (
  token text primary key,
  created_at timestamp not null,
  updated_at timestamp not null,
  user_id    uuid      not null,
  expires_at timestamp not null,
  revoked_at timestamp,

  constraint fk_refresh_tokens_user_id
  foreign key (user_id) references users (id)
);

create index idx_refresh_tokens_user_id
on refresh_tokens (user_id);

create index idx_refresh_tokens_token
on refresh_tokens (token);


-- +goose Down
drop index idx_refresh_tokens_token;
drop index idx_refresh_tokens_user_id;
drop table refresh_tokens;
