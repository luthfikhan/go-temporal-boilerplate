package example

import (
	"context"
	"errors"
	"log"
	"scheduler-service/scheduler"
	"scheduler-service/scheduler/example/activity"
	"scheduler-service/scheduler/example/workflow"

	"go.temporal.io/sdk/client"
	"go.temporal.io/sdk/temporal"
	"go.temporal.io/sdk/worker"
)

type ExampleScheduler struct {
	w  worker.Worker
	sh client.ScheduleHandle
}

func (s *ExampleScheduler) Run(ctx context.Context, sc client.ScheduleClient) {
	sh, err := sc.Create(ctx, client.ScheduleOptions{
		ID: "backup-schedule",
		Spec: client.ScheduleSpec{
			CronExpressions: []string{"* * * * *"},
		},
		Action: &client.ScheduleWorkflowAction{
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

	s.w.Stop()
}

func New(c client.Client, exam activity.ExampleActivity) scheduler.IScheduler {
	w := worker.New(c, "backup-queue", worker.Options{})
	w.RegisterWorkflow(workflow.BackupWorkflow)
	w.RegisterActivity(exam.BackupActivity)

	log.Println("Starting Temporal worker...")

	err := w.Start()
	if err != nil {
		log.Fatalf("Failed to run worker: %v", err)
	}

	return &ExampleScheduler{
		w: w,
	}
}
