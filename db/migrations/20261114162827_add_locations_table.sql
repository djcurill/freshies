-- +goose Up
create table locations (
  id bigserial primary key,
  name text not null,
  slug text not null unique,
  url text not null check (url ~* '^https://'),
  kind text not null
);

-- +goose Down
drop table locations;
