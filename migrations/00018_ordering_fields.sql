-- +goose Up
-- +goose NO TRANSACTION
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

-- +goose Down
-- +goose StatementBegin

alter table torrent_contents
  drop index torrent_contents_files_count_coalesce_idx;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrent_contents
  drop index torrent_contents_seeders_coalesce_idx;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrent_contents
  drop index torrent_contents_leechers_coalesce_idx;
-- +goose StatementEnd

-- +goose StatementBegin

alter table torrent_contents
  drop column size;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrent_contents
  drop column files_count;
-- +goose StatementEnd
