-- +goose Up
-- +goose NO TRANSACTION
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

-- +goose Down
-- +goose StatementBegin

drop table if exists torrent_pieces;
-- +goose StatementEnd

-- +goose StatementBegin

alter table `torrents`
  add column `piece_length` bigint;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrents`
  add column `pieces` longblob;
-- +goose StatementEnd
