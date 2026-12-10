-- +goose Up
-- +goose NO TRANSACTION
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

-- +goose Down
-- +goose StatementBegin

alter table `torrents`
  add column `single_file` tinyint(1);
-- +goose StatementEnd

-- +goose StatementBegin
update `torrents`
set `single_file` = case
                      when `files_status` = 'single' then 1
                      when `files_status` = 'multi' then 0
                      else null
                    end;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrents`
  drop column `extension`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrents`
  drop column `files_status`;
-- +goose StatementEnd

-- +goose StatementBegin
alter table `torrents`
  add column `extension` varchar(191) generated always as (case
                                                           when `single_file`
                                                             and lower(`name`) regexp '[^/.]\\.[a-z0-9]+$'
                                                             then regexp_substr(lower(`name`), '[a-z0-9]+$') end) stored;
-- +goose StatementEnd

-- +goose StatementBegin
create index torrents_extension_idx on torrents (extension);
-- +goose StatementEnd
