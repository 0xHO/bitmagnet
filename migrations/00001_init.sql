-- +goose Up
-- +goose NO TRANSACTION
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

-- +goose Down
-- +goose StatementBegin

drop table if exists content_collections_content;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists content_attributes;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists content_collections;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists torrent_contents;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists torrent_files;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists torrents_torrent_sources;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists torrents;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists content;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists metadata_sources;
-- +goose StatementEnd

-- +goose StatementBegin
drop table if exists torrent_sources;
-- +goose StatementEnd
