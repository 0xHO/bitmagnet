-- +goose Up
-- +goose NO TRANSACTION
-- +goose StatementBegin

-- The PostgreSQL plpgsql function budgeted_count(query, budget) used EXPLAIN (FORMAT JSON) to
-- estimate the cost of an arbitrary query and to short-circuit the count when the plan cost
-- exceeded the budget. MySQL has no equivalent server-side construct (no plpgsql, no
-- EXPLAIN (FORMAT JSON) inside a stored routine), so the function is not created here.
-- The budgeted count now lives in the Go application layer (dao/budgeted_count.go), which
-- must be recalibrated against the MySQL optimiser cost model.
select 1;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- No server-side function to drop; the Go implementation is the only implementation.
select 1;
-- +goose StatementEnd
