package scheduler

import (
	"context"

	"go.temporal.io/sdk/client"
)

type IScheduler interface {
	Run(ctx context.Context, sc client.ScheduleClient)
	Stop(ctx context.Context)
}

type Scheduler struct {
	exp IScheduler
	c   client.Client
}

func New(c client.Client, exp IScheduler) *Scheduler {
	return &Scheduler{
		exp: exp,
		c:   c,
	}
}

func (s *Scheduler) Run(ctx context.Context) *Scheduler {
	sc := s.c.ScheduleClient()

	// Register scheduler
	s.exp.Run(ctx, sc)

	return &Scheduler{}
}

func (s *Scheduler) Stop(ctx context.Context) {
	// Unregister scheduler
	s.exp.Stop(ctx)

	s.c.Close()
}
