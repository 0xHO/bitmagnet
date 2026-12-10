-- +goose Up
-- +goose NO TRANSACTION
-- +goose StatementBegin

alter table queue_jobs
  add column priority int not null default 0;
-- +goose StatementEnd

-- +goose StatementBegin

alter table queue_jobs
  drop index queue_jobs_id_queue_status_run_after_idx;
-- +goose StatementEnd

-- +goose StatementBegin
create index queue_jobs_id_queue_status_priority_run_after_idx on queue_jobs (id, queue, status, priority, run_after);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

alter table queue_jobs
  drop column priority;
-- +goose StatementEnd

-- +goose StatementBegin
create index queue_jobs_id_queue_status_run_after_idx on queue_jobs (id, queue, status, run_after);
-- +goose StatementEnd
