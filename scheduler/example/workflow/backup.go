package workflow

import (
	"time"

	"go.temporal.io/sdk/workflow"
)

func BackupWorkflow(ctx workflow.Context) error {
	// Konfigurasi opsi activity
	ao := workflow.ActivityOptions{
		StartToCloseTimeout: time.Minute * 5,
	}
	ctx = workflow.WithActivityOptions(ctx, ao)

	// Jalankan activity
	var result string
	err := workflow.ExecuteActivity(ctx, "BackupActivity", "database").Get(ctx, &result)
	if err != nil {
		return err
	}

	workflow.GetLogger(ctx).Info("Backup completed", "result", result)
	return nil
}
