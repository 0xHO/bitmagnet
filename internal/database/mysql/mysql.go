package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/bitmagnet-io/bitmagnet/internal/lazy"
	// register the MySQL driver with database/sql
	_ "github.com/go-sql-driver/mysql"
	"go.uber.org/fx"
	"go.uber.org/zap"
)

type Params struct {
	fx.In
	Config Config
	Logger *zap.SugaredLogger
}

type Result struct {
	fx.Out
	SQLDB lazy.Lazy[*sql.DB]
	// DBWait allows long-lived components (e.g. the blocking filter manager)
	// to delay the closing of the database connection until they have finished.
	DBWait  *sync.WaitGroup `name:"db_pool_wait"`
	AppHook fx.Hook         `group:"app_hooks"`
}

func New(p Params) (Result, error) {
	stopped := make(chan struct{})
	waitGroup := &sync.WaitGroup{}
	lazyDB := lazy.New(func() (*sql.DB, error) {
		db, dbErr := sql.Open("mysql", p.Config.CreateDSN())
		if dbErr != nil {
			return nil, dbErr
		}

		db.SetMaxOpenConns(0) // unlimited
		db.SetMaxIdleConns(10)
		db.SetConnMaxLifetime(time.Hour)
		db.SetConnMaxIdleTime(time.Minute * 10)

		if pingErr := waitForPing(context.Background(), p.Logger, db); pingErr != nil {
			_ = db.Close()
			return nil, pingErr
		}

		go func() {
			<-stopped
			// wait for services to be finished with the db before closing
			waitGroup.Wait()

			_ = db.Close()
		}()

		return db, nil
	})

	return Result{
		SQLDB:  lazyDB,
		DBWait: waitGroup,
		AppHook: fx.Hook{
			OnStop: func(context.Context) error {
				close(stopped)
				return nil
			},
		},
	}, nil
}

func waitForPing(ctx context.Context, logger *zap.SugaredLogger, db *sql.DB) error {
	i := 0

	var err error

	for {
		if ctx.Err() != nil {
			err = ctx.Err()
			break
		}

		err = db.PingContext(ctx)
		if err == nil {
			return nil
		}

		i++
		if i > 10 {
			break
		}
		select {
		case <-ctx.Done():
			break
		case <-time.After(time.Second):
			logger.Warnw("failed to ping database, retrying...", "error", err)
			break
		}
	}

	return fmt.Errorf("timed out waiting for ping: %w", err)
}
