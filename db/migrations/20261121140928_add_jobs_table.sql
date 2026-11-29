-- +goose Up
create table jobs (
  id bigint generated always as identity primary key,
  location_id bigint not null references locations (id) on delete cascade,
  name text not null unique,
  cron text not null,
  enabled boolean not null default false,
  updated_at timestamptz not null default now()
);

-- +goose Down
drop table jobs;
