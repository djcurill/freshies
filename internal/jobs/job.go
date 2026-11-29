package jobs

import (
	"context"

	"github.com/djcurill/freshies/internal/models"
)

// JobRunner is anything the scheduler can run for a job config.
type JobRunner interface {
	Run(ctx context.Context, cfg models.JobConfig) error
}
