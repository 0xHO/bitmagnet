-- +goose Up
-- +goose NO TRANSACTION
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

-- +goose Down
-- +goose StatementBegin

alter table `content`
  drop column `tsv`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `content`
  add column `search_string` longtext null;
-- +goose StatementEnd

-- +goose StatementBegin
update `content`
set `search_string` = ''
where `search_string` is null;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `content`
  modify column `search_string` longtext not null;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `content`
  add column `tsv` longtext generated always as (`search_string`) stored not null;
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
  add column `search_string` longtext null;
-- +goose StatementEnd

-- +goose StatementBegin
update `torrent_contents`
set `search_string` = ''
where `search_string` is null;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrent_contents`
  modify column `search_string` longtext not null;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrent_contents`
  add column `tsv` longtext generated always as (`search_string`) stored not null;
-- +goose StatementEnd

-- +goose StatementBegin
create fulltext index torrent_contents_tsv_idx on torrent_contents (tsv);
-- +goose StatementEnd

-- +goose StatementBegin

alter table `torrents`
  add column `search_string` longtext null;
-- +goose StatementEnd

-- +goose StatementBegin
update `torrents`
set `search_string` = ''
where `search_string` is null;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrents`
  modify column `search_string` longtext not null;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrents`
  add column `tsv` longtext generated always as (`search_string`) stored not null;
-- +goose StatementEnd

-- +goose StatementBegin
create fulltext index torrents_tsv_idx on torrents (tsv);
-- +goose StatementEnd
