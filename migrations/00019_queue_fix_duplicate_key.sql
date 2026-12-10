-- +goose Up
-- +goose NO TRANSACTION
-- +goose StatementBegin

-- MySQL does not allow selecting from the table that is being deleted in a sub-query, so the
-- pending fingerprints are collected in a derived table first.
DELETE qj
FROM queue_jobs qj
         JOIN (SELECT DISTINCT fingerprint FROM queue_jobs WHERE status = 'pending') p
              ON p.fingerprint = qj.fingerprint
WHERE qj.status = 'retry';
-- +goose StatementEnd

-- +goose StatementBegin

-- The PostgreSQL partial unique index on (fingerprint, status) WHERE status IN ('pending','retry')
-- was replaced in 00012 by the unique index on the generated column queue_jobs.fingerprint_active,
-- which already enforces one active (pending/retry) job per fingerprint. The MySQL index
-- queue_jobs_fingerprint_status_idx therefore does not exist and there is nothing to drop.
-- The equivalent of the PostgreSQL queue_jobs_fingerprint_idx index is queue_jobs_fingerprint_active_idx.
select 1;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- The unique constraint on the generated column queue_jobs.fingerprint_active is recreated
-- below; it is functionally equivalent to the PostgreSQL partial unique index on
-- (fingerprint, status) WHERE status IN ('pending','retry').
select 1;
-- +goose StatementEnd
