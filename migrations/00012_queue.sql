-- +goose Up
-- +goose NO TRANSACTION
-- +goose StatementBegin

-- The PostgreSQL enum type queue_job_status becomes an inline MySQL enum column.
CREATE TABLE IF NOT EXISTS queue_jobs
(
  id                varchar(191)   NOT NULL PRIMARY KEY default (uuid()),
  fingerprint       varchar(191)   NOT NULL,
  queue             varchar(64)    NOT NULL,
  status            enum('pending', 'processed', 'retry', 'failed') NOT NULL default 'pending',
  payload           json           NOT NULL,
  retries           int            NOT NULL default 0,
  max_retries       int            NOT NULL default 0,
  run_after         datetime(6)    not null,
  ran_at            datetime(6),
  error             longtext,
  deadline          datetime(6),
  -- PostgreSQL interval; MySQL stores the duration in whole seconds (bigint).
  archival_duration bigint         not null,
  created_at        datetime(6)    not null,
  -- Reproduces the PostgreSQL partial unique index on (fingerprint, status)
  -- WHERE status IN ('pending','retry'): MySQL allows any number of NULLs in a unique index,
  -- so only 'active' rows (pending/retry) are constrained.
  fingerprint_active varchar(191) generated always as (case
                                                         when status in ('pending', 'retry')
                                                           then fingerprint
                                                         else null end) stored
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin

CREATE INDEX queue_jobs_queue_status_idx ON queue_jobs (queue, status);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX queue_jobs_id_queue_status_run_after_idx ON queue_jobs (id, queue, status, run_after);
-- +goose StatementEnd

-- +goose StatementBegin
-- The PostgreSQL GIN index on (queue, payload) has no MySQL equivalent: payload is a JSON
-- column and JSON columns cannot be indexed directly. The queue column is indexed above.
CREATE UNIQUE INDEX queue_jobs_fingerprint_active_idx ON queue_jobs (fingerprint_active);
-- +goose StatementEnd

-- +goose StatementBegin

-- The PostgreSQL queue_announce_job() trigger function used pg_notify() to wake up the
-- queue server. MySQL has no notification mechanism, so the trigger is not created and the
-- Go queue server polls instead.

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

DROP TABLE IF EXISTS queue_jobs;
-- +goose StatementEnd
