-- +goose Up
-- +goose NO TRANSACTION
-- +goose StatementBegin

create index torrent_contents_updated_at_idx on torrent_contents (updated_at);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrent_contents_content_type_updated_at_idx on torrent_contents (content_type, updated_at);
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_torrent_sources_updated_at_idx on torrents_torrent_sources (updated_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

alter table torrent_contents
  drop index torrent_contents_updated_at_idx;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrent_contents
  drop index torrent_contents_content_type_updated_at_idx;
-- +goose StatementEnd

-- +goose StatementBegin
alter table torrents_torrent_sources
  drop index torrents_torrent_sources_updated_at_idx;
-- +goose StatementEnd
