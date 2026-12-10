-- +goose Up
-- +goose NO TRANSACTION
-- +goose StatementBegin

-- MySQL port notes:
--   * torrent_contents_id_idx (PostgreSQL pg_trgm GIST on id) has no MySQL equivalent and was
--     never created, so there is nothing to drop.
--   * torrent_contents_languages_idx (plain btree on a jsonb column) cannot exist in MySQL:
--     JSON columns cannot be indexed directly, so the index was never created.
--   * The PostgreSQL GIN index on torrent_contents(tsv) is replaced by the FULLTEXT index that
--     was created in 00006; it is dropped and recreated below.
alter table torrent_contents
  drop index torrent_contents_tsv_idx;
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_content_type_tsv_idx on torrent_contents (content_type);
-- +goose StatementEnd

-- +goose StatementBegin
create fulltext index torrent_contents_tsv_idx on torrent_contents (tsv);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

alter table torrent_contents
  drop index torrent_contents_content_type_tsv_idx;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrent_contents
  drop index torrent_contents_tsv_idx;
-- +goose StatementEnd

-- +goose StatementBegin
-- The PostgreSQL pg_trgm GIST index on id and the plain index on languages are not portable
-- to MySQL and are not recreated.
create fulltext index torrent_contents_tsv_idx on torrent_contents (tsv);
-- +goose StatementEnd
