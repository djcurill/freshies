-- +goose Up
alter table jobs add column runner_key text not null;

-- +goose Down
alter table jobs drop column runner_key;
