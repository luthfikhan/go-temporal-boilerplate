package workers

import (
	"context"
	"scheduler-service/workers/scheduler"

	"go.temporal.io/sdk/worker"
)

type RegisterFunc func(w worker.Worker)

type IWorker interface {
	Run(ctx context.Context)
	Stop(ctx context.Context)
	Register(reg RegisterFunc)
}

type Workers struct {
	SchedulerWorker scheduler.IScheduler
}

type workerImpl struct {
	workers Workers
}

// Register implements IWorker.
func (w *workerImpl) Register(reg RegisterFunc) {
	w.workers.SchedulerWorker.Register(reg)
}

// Run implements IWorker.
func (w *workerImpl) Run(ctx context.Context) {
	w.workers.SchedulerWorker.Run(ctx)
}

// Stop implements IWorker.
func (w *workerImpl) Stop(ctx context.Context) {
	w.workers.SchedulerWorker.Stop(ctx)
}

func New(workers Workers) IWorker {
	return &workerImpl{workers: workers}
}
