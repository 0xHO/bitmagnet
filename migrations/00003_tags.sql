-- +goose Up
-- +goose NO TRANSACTION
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

-- +goose Down
-- +goose StatementBegin

drop table if exists torrent_tags;
-- +goose StatementEnd
