-- +goose Up
-- +goose NO TRANSACTION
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

-- +goose Down
-- +goose StatementBegin

alter table torrent_contents
  drop column seeders;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrent_contents
  drop column leechers;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrent_contents
  drop column published_at;
-- +goose StatementEnd

-- +goose StatementBegin

alter table torrents_torrent_sources
  add column bfsd longblob;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrents_torrent_sources
  add column bfpe longblob;
-- +goose StatementEnd
