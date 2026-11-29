-- +goose Up
create table snow_reports (
  id bigserial primary key,
  location_id bigserial not null references locations (id) on delete cascade,
  scraped_at timestamptz not null default now(),
  base_depth integer check (base_depth >= 0),
  snowfall_24h integer check (snowfall_24h >= 0),
  total_snowfall integer check (total_snowfall >= 0),
  unique (location_id, scraped_at)
);

-- +goose Down
drop table snow_reports;
