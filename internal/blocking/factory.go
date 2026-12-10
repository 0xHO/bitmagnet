package blocking

import (
	"context"
	"database/sql"
	"sync"
	"time"

	"github.com/bitmagnet-io/bitmagnet/internal/lazy"
	"github.com/bitmagnet-io/bitmagnet/internal/protocol"
	"go.uber.org/fx"
)

type Params struct {
	fx.In
	DB     lazy.Lazy[*sql.DB]
	DBWait *sync.WaitGroup `name:"db_pool_wait"`
}

type Result struct {
	fx.Out
	Manager lazy.Lazy[Manager]
	AppHook fx.Hook `group:"app_hooks"`
}

func New(params Params) Result {
	lazyManager := lazy.New[Manager](func() (Manager, error) {
		db, err := params.DB.Get()
		if err != nil {
			return nil, err
		}

		params.DBWait.Add(1)

		return &manager{
			db:            db,
			buffer:        make(map[protocol.ID]struct{}, 1000),
			maxBufferSize: 1000,
			maxFlushWait:  time.Minute * 5,
		}, nil
	})

	return Result{
		Manager: lazyManager,
		AppHook: fx.Hook{
			OnStop: func(ctx context.Context) error {
				return lazyManager.IfInitialized(func(m Manager) error {
					defer params.DBWait.Done()
					return m.Flush(ctx)
				})
			},
		},
	}
}
