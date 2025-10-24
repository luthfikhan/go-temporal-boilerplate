package activity

import (
	"context"
	"fmt"
	"time"
)

type ExampleActivity interface {
	BackupActivity(ctx context.Context, target string) (string, error)
}

type exampleActivity struct {
}

// BackupActivity implements ExampleActivity.
func (e *exampleActivity) BackupActivity(ctx context.Context, target string) (string, error) {
	// Simulasi proses backup
	fmt.Printf("Backing up %s...\n", target)
	time.Sleep(10 * time.Second)

	return fmt.Sprintf("Backup of %s completed", target), nil
}

func New() ExampleActivity {
	return &exampleActivity{}
}
