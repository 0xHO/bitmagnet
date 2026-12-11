-- +goose Up
-- +goose NO TRANSACTION

-- The crawler persists real-world torrent metadata, and both the torrent name and
-- the file paths routinely exceed 191 characters (utf8mb4). The MySQL port had
-- narrowed the upstream PostgreSQL "text" columns to varchar(191), which made
-- inserts fail with:
--   Error 1406 (22001): Data too long for column 'name' at row N
-- Widen both columns to longtext and keep the indexes usable via prefix lengths.

-- +goose StatementBegin
alter table torrents drop index torrents_name_idx;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrents modify column `name` longtext not null;
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_name_idx on torrents (`name`(191));
-- +goose StatementEnd

-- torrent_files.path is part of the primary key upstream, so the uniqueness
-- constraint has to be preserved with a hash column: MySQL cannot index a
-- longtext column without a prefix length, and a prefix primary key would
-- collapse distinct paths that share a 191 character prefix.
-- +goose StatementBegin
alter table torrent_files drop primary key;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrent_files modify column `path` longtext not null;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrent_files add column path_hash binary(32) generated always as (unhex(sha2(`path`, 256))) stored not null;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrent_files add primary key (info_hash, path_hash);
-- +goose StatementEnd
