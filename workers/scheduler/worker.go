package scheduler

import (
	"context"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

type IScheduler interface {
	Run(ctx context.Context)
	Stop(ctx context.Context)
	Register(reg func(w worker.Worker))
}

type SchedulerWorker struct {
	w worker.Worker
}

// Register implements IScheduler.
func (s *SchedulerWorker) Register(reg func(w worker.Worker)) {
	reg(s.w)
}

// Run implements IScheduler.
func (s *SchedulerWorker) Run(ctx context.Context) {
	s.w.Start()
}

// Stop implements IScheduler.
func (s *SchedulerWorker) Stop(ctx context.Context) {
	s.w.Stop()
}

func New(c client.Client) IScheduler {
	w := worker.New(c, "backup-queue", worker.Options{})

	return &SchedulerWorker{
		w: w,
	}
}
