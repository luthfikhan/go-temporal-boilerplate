package example

import (
	"context"
	"errors"
	"log"
	"scheduler-service/scheduler"
	"scheduler-service/scheduler/example/activity"
	"scheduler-service/scheduler/example/workflow"
	"scheduler-service/workers"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
)

type ExampleScheduler struct {
	works workers.IWorker
	sh    client.ScheduleHandle
	exam  activity.ExampleActivity
}

// Register implements scheduler.IScheduler.
func (s *ExampleScheduler) Register(w worker.Worker) {
	w.RegisterWorkflow(workflow.BackupWorkflow)
	w.RegisterActivity(s.exam.BackupActivity)
}

func (s *ExampleScheduler) Run(ctx context.Context, sc client.ScheduleClient) {
	sh, err := sc.Create(ctx, client.ScheduleOptions{
		ID: "backup-schedule",
		Spec: client.ScheduleSpec{
			CronExpressions: []string{"* * * * *"},
		},
		Action: &client.ScheduleWorkflowAction{
			ID:        "example-scheduler",
			Workflow:  workflow.BackupWorkflow,
			TaskQueue: "backup-queue",
		},
	})

	if err != nil {
		if errors.Is(err, temporal.ErrScheduleAlreadyRunning) {
			sh = sc.GetHandle(ctx, "backup-schedule")
		} else {
			log.Fatalf("Failed to create schedule: %v", err)
		}
	}

	s.sh = sh
}

func (s *ExampleScheduler) Stop(ctx context.Context) {
	if s.sh != nil {
		err := s.sh.Delete(ctx)
		if err != nil {
			log.Fatalf("Failed to delete schedule: %v", err)
		}
	}
}

func New(w workers.IWorker, exam activity.ExampleActivity) scheduler.IScheduler {
	return &ExampleScheduler{
		works: w,
		exam:  exam,
	}
}
