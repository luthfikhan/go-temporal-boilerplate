package scheduler

import (
	"context"
	"scheduler-service/workers"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/worker"
)

type IScheduler interface {
	Run(ctx context.Context, sc client.ScheduleClient)
	Stop(ctx context.Context)
	Register(m worker.Worker)
}

type Scheduler struct {
	exp   IScheduler
	c     client.Client
	works workers.IWorker
}

func New(c client.Client, exp IScheduler, works workers.IWorker) *Scheduler {
	works.Register(func(w worker.Worker) {
		exp.Register(w)
	})

	return &Scheduler{
		exp:   exp,
		c:     c,
		works: works,
	}
}

func (s *Scheduler) Run(ctx context.Context) {
	sc := s.c.ScheduleClient()

	// Run workers
	s.works.Run(ctx)

	// Register scheduler
	s.exp.Run(ctx, sc)
}

func (s *Scheduler) Stop(ctx context.Context) {
	// Unregister scheduler
	s.exp.Stop(ctx)

	// Stop workers
	s.works.Stop(ctx)

	s.c.Close()
}
