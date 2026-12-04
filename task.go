package kiln

import (
	"context"
	"database/sql"
	"time"

	"github.com/CL0UD6LOCK/kiln/internal/base"
	"github.com/CL0UD6LOCK/kiln/internal/mysql"
	"github.com/CL0UD6LOCK/kiln/internal/worker"
)

type TaskMessage = base.TaskMessage
type Handler = worker.Handler

type Queue struct {
	store *mysql.Store
	pool  *worker.Pool
}

func NewMySQL(db *sql.DB, handler Handler, concurrency int, pollInterval time.Duration) *Queue {
	store := mysql.NewStore(db)
	pool := worker.NewPool(store, handler, concurrency, pollInterval)

	return &Queue{store: store, pool: pool}
}

func (q *Queue) Enqueue(ctx context.Context, msg *TaskMessage) error {
	err := q.store.Enqueue(ctx, msg)
	return err
}

func (q *Queue) Start() {
	q.pool.Start()
}

func (q *Queue) Shutdown() {
	q.pool.Shutdown()
}
