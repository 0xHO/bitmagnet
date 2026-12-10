-- +goose Up
-- +goose NO TRANSACTION
-- +goose StatementBegin

alter table torrents
  add column files_count int;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

alter table torrents
  drop column files_count;
-- +goose StatementEnd
