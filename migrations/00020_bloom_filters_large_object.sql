-- +goose Up
-- +goose NO TRANSACTION
-- +goose StatementBegin

-- The PostgreSQL migration moved the bloom filter bytes into a large object and stored only
-- its OID in bloom_filters.oid. MySQL has no large object facility, so the bytes stay in the
-- bloom_filters.bytes longblob column created in 00005 and no oid column is added.
-- This migration is therefore a documented no-op.
select 1;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Nothing to undo: the bytes column was never replaced by a large object reference.
select 1;
-- +goose StatementEnd
