-- +goose Up
create table job_runs(
  id bigserial primary key,
  job_config_id bigint not null references jobs (id) on delete cascade,
  status text not null
    constraint job_runs_status_check
    check (status in ('scheduled', 'running', 'success', 'failed')),
  scheduled_time timestamptz not null default now(),
  start_time timestamptz,
  finish_time timestamptz
);

-- +goose Down
drop table job_runs;
