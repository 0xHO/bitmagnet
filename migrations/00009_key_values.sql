-- +goose Up
-- +goose NO TRANSACTION
-- +goose StatementBegin

create table key_values
(
  `key`      varchar(64) primary key,
  `value`    longtext      not null,
  created_at datetime(6)  not null,
  updated_at datetime(6)  not null
) engine = InnoDB
  default charset = utf8mb4 collate = utf8mb4_0900_ai_ci;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

drop table if exists key_values;
-- +goose StatementEnd
