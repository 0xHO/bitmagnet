-- +goose Up
-- +goose NO TRANSACTION

-- ==== squashed from 00001_init.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

create table torrent_sources
(
  `key`      varchar(64) primary key,
  name       longtext                    not null,
  created_at datetime(6)                 not null,
  updated_at datetime(6)                 not null
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin

insert into torrent_sources (`key`, name, created_at, updated_at)
values ('dht', 'DHT', current_timestamp(6), current_timestamp(6)),
       ('rarbg', 'RARBG', current_timestamp(6), current_timestamp(6));
-- +goose StatementEnd

-- +goose StatementBegin

create table torrents
(
  info_hash     varbinary(20)              not null primary key,
  name          varchar(191)               not null,
  size          bigint                     not null,
  private       tinyint(1)                 not null,
  single_file   tinyint(1),
  extension     varchar(191) generated always as (case
                                                    when single_file
                                                      then regexp_substr(lower(name), '[a-z0-9]+$') end) stored,
  piece_length  bigint,
  pieces        longblob,
  search_string longtext                    not null,
  tsv           longtext generated always as (search_string) stored not null,
  created_at    datetime(6)                not null,
  updated_at    datetime(6)                not null
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_name_idx on torrents (name);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_size_idx on torrents (size);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_single_file_idx on torrents (single_file);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_extension_idx on torrents (extension);
-- +goose StatementEnd

-- +goose StatementBegin
-- PostgreSQL indexed the whole text column; MySQL requires a prefix length for TEXT/BLOB indexes.
create index torrents_search_string_idx on torrents (search_string(191));
-- +goose StatementEnd

-- +goose StatementBegin
create fulltext index torrents_tsv_idx on torrents (tsv);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_created_at_idx on torrents (created_at);
-- +goose StatementEnd

-- +goose StatementBegin

create table torrents_torrent_sources
(
  source       varchar(64)   not null references torrent_sources on delete cascade,
  info_hash    varbinary(20) not null references torrents on delete cascade,
  import_id    varchar(191),
  bfsd         longblob,
  bfpe         longblob,
  seeders      int,
  leechers     int,
  published_at datetime(6),
  created_at   datetime(6)  not null,
  updated_at   datetime(6)  not null,
  primary key (source, info_hash)
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_torrent_sources_info_hash_idx on torrents_torrent_sources (info_hash);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_torrent_sources_import_id_idx on torrents_torrent_sources (import_id);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_torrent_sources_seeders_idx on torrents_torrent_sources (seeders);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_torrent_sources_leechers_idx on torrents_torrent_sources (leechers);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_torrent_sources_created_at_idx on torrents_torrent_sources (created_at);
-- +goose StatementEnd

-- +goose StatementBegin

create table torrent_files
(
  info_hash  varbinary(20) not null references torrents on delete cascade,
  `index`    int           not null,
  path       varchar(191)  not null,
  extension  varchar(191) generated always as (case
                                                 when lower(path) regexp '[^/.]\\.[a-z0-9]+$'
                                                   then regexp_substr(lower(path), '[a-z0-9]+$') end) stored,
  size       bigint        not null,
  created_at datetime(6)   not null,
  updated_at datetime(6)   not null,
  primary key (info_hash, path),
  unique (info_hash, `index`)
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_files_size_idx on torrent_files (size);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_files_extension_idx on torrent_files (extension);
-- +goose StatementEnd

-- +goose StatementBegin

create table metadata_sources
(
  `key`      varchar(64) primary key,
  name       longtext      not null,
  created_at datetime(6)  not null,
  updated_at datetime(6)  not null
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin

insert into metadata_sources (`key`, name, created_at, updated_at)
values ('tmdb', 'TMDB', current_timestamp(6), current_timestamp(6)),
       ('imdb', 'IMDB', current_timestamp(6), current_timestamp(6)),
       ('tvdb', 'The TVDB', current_timestamp(6), current_timestamp(6));
-- +goose StatementEnd

-- +goose StatementBegin

create table content
(
  type              varchar(32)  not null,
  source            varchar(64)  not null references metadata_sources on delete cascade,
  id                varchar(191) not null,
  title             longtext      not null,
  release_date      date,
  release_year      int,
  adult             tinyint(1),
  original_language varchar(191),
  original_title    longtext,
  overview          longtext,
  runtime           int,
  popularity        float,
  vote_average      float,
  vote_count        bigint,
  search_string     longtext      not null,
  tsv               longtext generated always as (search_string) stored not null,
  created_at        datetime(6)  not null,
  updated_at        datetime(6)  not null,
  primary key (type, source, id),
  constraint content_release_date_check check ((release_date is null) or (release_year = year(release_date)))
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin
create index content_type_idx on content (type);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_source_idx on content (source);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_id_idx on content (id);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_release_date_idx on content (release_date);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_adult_idx on content (adult);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_original_language_idx on content (original_language);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_popularity_idx on content (popularity);
-- +goose StatementEnd

-- +goose StatementBegin
-- The PostgreSQL pg_trgm GIST index on search_string has no MySQL equivalent and is not created.
create fulltext index content_tsv_idx on content (tsv);
-- +goose StatementEnd

-- +goose StatementBegin

create table content_attributes
(
  content_type   varchar(32)  not null,
  content_source varchar(64)  not null references metadata_sources on delete cascade,
  content_id     varchar(191) not null,
  source         varchar(64)  not null references metadata_sources on delete cascade,
  `key`          varchar(64)  not null,
  `value`        longtext      not null,
  created_at     datetime(6)  not null,
  updated_at     datetime(6)  not null,
  primary key (content_type, content_source, content_id, source, `key`),
  unique (content_type, content_source, content_id, source, `key`),
  foreign key (content_type, content_source, content_id) references content (type, source, id) on delete cascade
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin
create index content_attributes_source_key_idx on content_attributes (source, `key`);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_attributes_source_idx on content_attributes (source);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_attributes_key_idx on content_attributes (`key`);
-- +goose StatementEnd

-- +goose StatementBegin

create table content_collections
(
  type       varchar(32)  not null,
  source     varchar(64)  not null references metadata_sources on delete cascade,
  id         varchar(191) not null,
  name       varchar(191) not null,
  created_at datetime(6)  not null,
  updated_at datetime(6)  not null,
  primary key (type, source, id)
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin
create index content_collections_type_idx on content_collections (type);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_collections_source_idx on content_collections (source);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_collections_id_idx on content_collections (id);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_collections_name_idx on content_collections (name);
-- +goose StatementEnd

-- +goose StatementBegin

create table content_collections_content
(
  content_type              varchar(32)  not null,
  content_source            varchar(64)  not null references metadata_sources (`key`) on delete cascade,
  content_id                varchar(191) not null,
  content_collection_type   varchar(32)  not null,
  content_collection_source varchar(64)  not null references metadata_sources on delete cascade,
  content_collection_id     varchar(191) not null,
  primary key (
               content_type, content_source, content_id, content_collection_type,
               content_collection_source, content_collection_id
    ),
  foreign key (content_type, content_source, content_id) references content (type, source, id) on delete cascade,
  foreign key (
               content_collection_type, content_collection_source,
               content_collection_id
    ) references content_collections (type, source, id) on delete cascade
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin
create index content_collections_content_content_type_idx on content_collections_content (content_type);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_collections_content_content_source_idx on content_collections_content (content_source);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_collections_content_content_id_idx on content_collections_content (content_id);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_collections_content_collection_type_idx on content_collections_content (content_collection_type);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_collections_content_collection_source_idx on content_collections_content (content_collection_source);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_collections_content_collection_id_idx on content_collections_content (content_collection_id);
-- +goose StatementEnd

-- +goose StatementBegin
-- InnoDB requires an index covering every foreign key column list.
create index content_collections_content_content_fk_idx on content_collections_content (content_type, content_source, content_id);
-- +goose StatementEnd

-- +goose StatementBegin
create index content_collections_content_collection_fk_idx on content_collections_content (content_collection_type, content_collection_source, content_collection_id);
-- +goose StatementEnd

-- +goose StatementBegin

create table torrent_contents
(
  -- MySQL does not allow a foreign key on a column that is referenced by a stored generated
  -- column, so the id is computed by a BEFORE INSERT trigger instead of a generated column.
  id               varchar(191) not null primary key,
  info_hash        varbinary(20) not null references torrents on delete cascade,
  content_type     varchar(32)  null,
  content_source   varchar(64)  null references metadata_sources on delete cascade,
  content_id       varchar(191) null,
  title            longtext      not null,
  release_date     date,
  release_year     int,
  external_ids     json,
  languages        json,
  episodes         json,
  video_resolution varchar(191),
  video_source     varchar(191),
  video_codec      varchar(191),
  video_3d         varchar(191),
  video_modifier   varchar(191),
  release_group    varchar(191),
  search_string    longtext      not null,
  tsv              longtext generated always as (search_string) stored not null,
  created_at       datetime(6)  not null,
  updated_at       datetime(6)  not null,
  unique (info_hash, content_type, content_source, content_id),
  -- InnoDB requires an index whose leftmost prefix is the foreign key column list.
  key torrent_contents_content_fk_idx (content_type, content_source, content_id),
  foreign key (content_type, content_source, content_id) references content (type, source, id) on delete cascade,
  constraint torrent_contents_content_type_check check ((content_type is not null) or (content_id is null)),
  constraint torrent_contents_content_source_check check ((content_source is null) or (content_id is not null)),
  constraint torrent_contents_release_date_check check ((release_date is null) or (release_year = year(release_date)))
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin
-- The PostgreSQL pg_trgm GIST index on id has no MySQL equivalent and is not created.
create trigger torrent_contents_id_before_insert
  before insert
  on torrent_contents
  for each row
  set new.id = concat(
    hex(new.info_hash), ':',
    coalesce(new.content_type, '?'), ':',
    coalesce(new.content_source, '?'), ':',
    coalesce(new.content_id, '?')
  );
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_content_type_idx on torrent_contents (content_type);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_content_source_idx on torrent_contents (content_source);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_content_id_idx on torrent_contents (content_id);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_content_source_content_id_idx on torrent_contents (content_source, content_id);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_release_date_idx on torrent_contents (release_date);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_release_year_idx on torrent_contents (release_year);
-- +goose StatementEnd

-- +goose StatementBegin
-- JSON columns cannot be indexed directly in MySQL; the indexes on external_ids/languages/episodes are dropped.
create index torrent_contents_video_resolution_idx on torrent_contents (video_resolution);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_video_source_idx on torrent_contents (video_source);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_video_codec_idx on torrent_contents (video_codec);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_video_modifier_idx on torrent_contents (video_modifier);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_video_3d_idx on torrent_contents (video_3d);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_release_group_idx on torrent_contents (release_group);
-- +goose StatementEnd

-- +goose StatementBegin
-- The PostgreSQL pg_trgm GIST index on search_string has no MySQL equivalent and is not created.
create fulltext index torrent_contents_tsv_idx on torrent_contents (tsv);
-- +goose StatementEnd

-- +goose StatementBegin
-- The foreign key index torrent_contents_content_fk_idx is declared inline in the create table statement.
-- InnoDB requires an index covering every foreign key column list.

-- +goose StatementEnd

-- ==== squashed from 00002_files_status.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

-- The PostgreSQL enum type "FilesStatus" becomes an inline MySQL enum column.
alter table `torrents`
  add column `files_status` enum('no_info', 'single', 'multi', 'over_threshold') not null default 'no_info';
-- +goose StatementEnd

-- +goose StatementBegin
update `torrents`
set `files_status` = case
                         when `single_file` is not null and `single_file` then 'single'
                         when `single_file` is not null and `single_file` = 0 then 'multi'
                         else 'no_info'
                       end;
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_files_status_idx on torrents (files_status);
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrents`
  drop column `extension`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrents`
  drop column `single_file`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrents`
  add column `extension` varchar(191) generated always as (case
                                                           when `files_status` = 'single'
                                                             and lower(`name`) regexp '[^/.]\\.[a-z0-9]+$'
                                                             then regexp_substr(lower(`name`), '[a-z0-9]+$') end) stored;
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_extension_idx on torrents (extension);
-- +goose StatementEnd

-- ==== squashed from 00003_tags.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

create table torrent_tags
(
  info_hash  varbinary(20) not null references torrents on delete cascade,
  name       varchar(191) not null,
  created_at datetime(6)  not null,
  updated_at datetime(6)  not null,
  primary key (info_hash, name),
  check (name regexp '^[a-z0-9]+(-[a-z0-9]+)*$')
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_tags_name_idx on torrent_tags (name);
-- +goose StatementEnd

-- +goose StatementBegin
-- The PostgreSQL pg_trgm GIST index on name has no MySQL equivalent and is not created.

-- +goose StatementEnd

-- ==== squashed from 00004_indexes.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

create index torrent_contents_updated_at_idx on torrent_contents (updated_at);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_content_type_updated_at_idx on torrent_contents (content_type, updated_at);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_torrent_sources_updated_at_idx on torrents_torrent_sources (updated_at);
-- +goose StatementEnd

-- ==== squashed from 00005_bloom_filters.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

create table bloom_filters
(
  `key`      varchar(64) primary key,
  bytes      longblob     not null,
  created_at datetime(6)  not null,
  updated_at datetime(6)  not null
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- ==== squashed from 00006_tsv.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

alter table `content`
  drop column `tsv`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `content`
  drop column `search_string`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `content`
  add column `tsv` longtext;
-- +goose StatementEnd

-- +goose StatementBegin
create fulltext index content_tsv_idx on content (tsv);
-- +goose StatementEnd

-- +goose StatementBegin

alter table `torrent_contents`
  drop column `tsv`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrent_contents`
  drop column `search_string`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrent_contents`
  add column `tsv` longtext;
-- +goose StatementEnd

-- +goose StatementBegin
create fulltext index torrent_contents_tsv_idx on torrent_contents (tsv);
-- +goose StatementEnd

-- +goose StatementBegin

alter table `torrents`
  drop column `tsv`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrents`
  drop column `search_string`;
-- +goose StatementEnd

-- ==== squashed from 00007_torrent_hints.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

create table torrent_hints
(
  info_hash        varbinary(20) not null primary key references torrents on delete cascade,
  content_type     varchar(32)  not null,
  content_source   varchar(64)  null references metadata_sources on delete cascade,
  content_id       varchar(191) null,
  title            longtext      null,
  release_year     int          null,
  languages        json         null,
  episodes         json         null,
  video_resolution varchar(191) null,
  video_source     varchar(191) null,
  video_codec      varchar(191) null,
  video_3d         varchar(191) null,
  video_modifier   varchar(191) null,
  release_group    varchar(191) null,
  created_at       datetime(6)  not null,
  updated_at       datetime(6)  not null,
  check ((content_source is null) or (content_id is not null))
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_hints_content_source_idx on torrent_hints (content_source);
-- +goose StatementEnd

-- +goose StatementBegin

-- MySQL does not allow dropping a column that is used by a check constraint.
alter table `torrent_contents`
  drop constraint `torrent_contents_release_date_check`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrent_contents`
  drop column `title`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrent_contents`
  drop column `external_ids`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrent_contents`
  drop column `release_date`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrent_contents`
  drop column `release_year`;
-- +goose StatementEnd

-- ==== squashed from 00008_fix_adult.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

-- Fix for pre-0.1.0 users:
delete from content where type = 'movie' and adult;
-- +goose StatementEnd

-- ==== squashed from 00009_key_values.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

create table key_values
(
  `key`      varchar(64) primary key,
  `value`    longtext      not null,
  created_at datetime(6)  not null,
  updated_at datetime(6)  not null
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- ==== squashed from 00010_budgeted_count.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

-- The PostgreSQL plpgsql function budgeted_count(query, budget) used EXPLAIN (FORMAT JSON) to
-- estimate the cost of an arbitrary query and to short-circuit the count when the plan cost
-- exceeded the budget. MySQL has no equivalent server-side construct (no plpgsql, no
-- EXPLAIN (FORMAT JSON) inside a stored routine), so the function is not created here.
-- The budgeted count now lives in the Go application layer (dao/budgeted_count.go), which
-- must be recalibrated against the MySQL optimiser cost model.
select 1;
-- +goose StatementEnd

-- ==== squashed from 00011_indexes.sql ====
-- (squashed: upstream migration boundary)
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

-- ==== squashed from 00012_queue.sql ====
-- (squashed: upstream migration boundary)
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

-- ==== squashed from 00013_torrent_pieces.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

create table torrent_pieces
(
  info_hash    varbinary(20) not null primary key references torrents on delete cascade,
  piece_length bigint        not null,
  pieces       longblob      not null,
  created_at   datetime(6)   not null
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose StatementBegin

insert into torrent_pieces (info_hash, piece_length, pieces, created_at)
select info_hash, piece_length, pieces, created_at
from torrents
where piece_length is not null
  and pieces is not null;
-- +goose StatementEnd

-- +goose StatementBegin

alter table `torrents`
  drop column `piece_length`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrents`
  drop column `pieces`;
-- +goose StatementEnd

-- ==== squashed from 00014_content_types.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

update torrent_contents set content_type = 'ebook' where content_type = 'book';
-- +goose StatementEnd

-- +goose StatementBegin
update torrent_hints set content_type = 'ebook' where content_type = 'book';
-- +goose StatementEnd

-- ==== squashed from 00015_queue_priority.sql ====
-- (squashed: upstream migration boundary)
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

-- ==== squashed from 00016_files.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

alter table torrents
  add column files_count int;
-- +goose StatementEnd

-- ==== squashed from 00017_ordering_fields.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

-- Drop some fairly useless columns that take up a lot of space:
alter table torrents_torrent_sources
  drop column bfsd,
  drop column bfpe;
-- +goose StatementEnd

-- +goose StatementBegin

alter table torrent_contents
  add column seeders int;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrent_contents
  add column leechers int;
-- +goose StatementEnd

-- +goose StatementBegin

alter table torrent_contents
  add column published_at datetime(6) not null default '1999-01-01 00:00:00';
-- +goose StatementEnd

-- +goose StatementBegin

create index torrent_contents_seeders_idx on torrent_contents (seeders);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_leechers_idx on torrent_contents (leechers);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_published_at_idx on torrent_contents (published_at);
-- +goose StatementEnd

-- ==== squashed from 00018_ordering_fields.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

alter table torrent_contents
  add column size bigint not null default 0;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrent_contents
  add column files_count int;
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_size_idx on torrent_contents (size);
-- +goose StatementEnd

-- +goose StatementBegin
-- MySQL functional key parts: equivalent of the PostgreSQL expression index.
create index torrent_contents_files_count_coalesce_idx on torrent_contents ((coalesce(files_count, 0)));
-- +goose StatementEnd

-- +goose StatementBegin

create index torrent_contents_seeders_coalesce_idx on torrent_contents ((coalesce(seeders, -1)));
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_leechers_coalesce_idx on torrent_contents ((coalesce(leechers, -1)));
-- +goose StatementEnd

-- ==== squashed from 00019_queue_fix_duplicate_key.sql ====
-- (squashed: upstream migration boundary)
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

-- ==== squashed from 00020_bloom_filters_large_object.sql ====
-- (squashed: upstream migration boundary)
-- +goose StatementBegin

-- The PostgreSQL migration moved the bloom filter bytes into a large object and stored only
-- its OID in bloom_filters.oid. MySQL has no large object facility, so the bytes stay in the
-- bloom_filters.bytes longblob column created in 00005 and no oid column is added.
-- This migration is therefore a documented no-op.
select 1;
-- +goose StatementEnd
