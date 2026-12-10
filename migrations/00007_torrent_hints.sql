-- +goose Up
-- +goose NO TRANSACTION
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

-- +goose Down
-- +goose StatementBegin

alter table `torrent_contents`
  add column `title` longtext null;
-- +goose StatementEnd

-- +goose StatementBegin
update `torrent_contents`
set `title` = ''
where `title` is null;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrent_contents`
  modify column `title` longtext not null;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrent_contents`
  add column `external_ids` json;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrent_contents`
  add column `release_date` date;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrent_contents`
  add column `release_year` int;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrent_contents`
  add constraint `torrent_contents_release_date_check` check ((release_date is null) or (release_year = year(release_date)));
-- +goose StatementEnd

-- +goose StatementBegin

drop table if exists torrent_hints;
-- +goose StatementEnd
