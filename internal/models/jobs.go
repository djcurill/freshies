package models

import (
	"database/sql"
	"errors"
	"fmt"
)

type JobModelInterface interface {
	UpsertJobConfig(j JobConfig) error
	UpsertJobConfigs(js []JobConfig) error
	GetEnabledJobConfigs() ([]JobConfig, error)
	GetByJobConfigById(id int) (JobConfig, error)
	CreateJobRun(j JobConfig) (int, error)
	UpdateJobRunStatus(id int, status JobStatus) error
	GetScheduledJobRuns() ([]JobRun, error)
}

type JobStatus string

const (
	JobStatusSuccess   JobStatus = "success"
	JobStatusFailed    JobStatus = "failed"
	JobStatusScheduled JobStatus = "scheduled"
	JobStatusRunning   JobStatus = "running"
)

func (js JobStatus) Valid() bool {
	switch js {
	case JobStatusSuccess, JobStatusFailed, JobStatusScheduled, JobStatusRunning:
		return true
	}
	return false
}

type JobConfig struct {
	ID         int
	LocationID int
	RunnerKey  string
	Name       string
	Cron       string
	Enabled    bool
	URL        string // from the joined location, not stored on jobs
}

type JobRun struct {
	ID          int
	JobConfigId int
	Status      JobStatus
}

type JobModel struct {
	DB *sql.DB
}

// upsertJobConfig inserts or updates a job by name and returns its ID.
func upsertJobConfig(ex executor, j JobConfig) (int, error) {
	stmt := `insert into jobs (name, location_id, runner_key, cron, enabled) values
		($1, $2, $3, $4, $5) on conflict (name)
		do update set
			location_id = excluded.location_id,
			enabled = excluded.enabled,
			cron = excluded.cron,
			runner_key = excluded.runner_key,
			updated_at = now()
		returning id
		`
	var id int
	if err := ex.QueryRow(stmt, j.Name, j.LocationID, j.RunnerKey, j.Cron, j.Enabled).Scan(&id); err != nil {
		return 0, fmt.Errorf("job upsert %s: %w", j.Name, err)
	}
	return id, nil
}

func (jm *JobModel) UpsertJobConfig(j JobConfig) error {
	_, err := upsertJobConfig(jm.DB, j)
	return err
}

func (jm *JobModel) UpsertJobConfigs(js []JobConfig) error {
	return withTx(jm.DB, func(tx *sql.Tx) error {
		for _, j := range js {
			if _, err := upsertJobConfig(tx, j); err != nil {
				return fmt.Errorf("upsert error %q: %w", j.Name, err)
			}
		}
		return nil
	})
}

func (jm *JobModel) GetEnabledJobConfigs() ([]JobConfig, error) {
	stmt := `select j.id, j.location_id, j.name, j.runner_key, j.cron, j.enabled, l.url
		from jobs j join locations l on l.id = j.location_id
		where j.enabled = true;`
	jobs := []JobConfig{}

	rows, err := jm.DB.Query(stmt)
	if err != nil {
		return nil, fmt.Errorf("get all jobs: %w", err)
	}

	defer rows.Close()

	for rows.Next() {
		var j JobConfig
		err := rows.Scan(&j.ID, &j.LocationID, &j.Name, &j.RunnerKey, &j.Cron, &j.Enabled, &j.URL)
		if err != nil {
			return nil, fmt.Errorf("error reading job: %w", err)
		}
		jobs = append(jobs, j)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate jobs: %w", err)
	}

	return jobs, nil
}

func (jm *JobModel) GetByJobConfigById(id int) (JobConfig, error) {
	stmt := `select j.id, j.location_id, j.name, j.runner_key, j.cron, l.url
		from jobs j join locations l on l.id = j.location_id
		where j.id = $1`
	var job JobConfig
	err := jm.DB.QueryRow(stmt, id).Scan(&job.ID, &job.LocationID, &job.Name, &job.RunnerKey, &job.Cron, &job.URL)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return JobConfig{}, ErrJobConfigNotFound
		}
		return JobConfig{}, err
	}
	return job, nil
}

func (jm *JobModel) CreateJobRun(j JobConfig) (int, error) {
	stmt := `insert into job_runs (job_config_id, status) values
		($1, $2)
	returning id
	`
	var id int
	err := jm.DB.QueryRow(stmt, j.ID, string(JobStatusScheduled)).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("create job run %s: %w", j.Name, err)
	}
	return id, nil
}

func (jm *JobModel) UpdateJobRunStatus(id int, status JobStatus) error {
	stmt := `update job_runs set status = $2 where id = $1`
	res, err := jm.DB.Exec(stmt, id, string(status))

	if err != nil {
		return fmt.Errorf("update job run with status %s: %w", string(status), err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("determine rows affected: %w", err)
	}

	if n == 0 {
		return fmt.Errorf("update job status: %w", ErrNotUpdated)
	}
	return nil
}

func (jm *JobModel) GetScheduledJobRuns() ([]JobRun, error) {
	stmt := `select id, job_config_id, status from job_runs
		where status = 'scheduled'`
	rows, err := jm.DB.Query(stmt)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return []JobRun{}, nil
		}
		return []JobRun{}, err
	}

	var jr JobRun
	jobRuns := []JobRun{}
	for rows.Next() {
		err := rows.Scan(&jr.ID, &jr.JobConfigId, &jr.Status)
		if err != nil {
			return []JobRun{}, nil
		}
		jobRuns = append(jobRuns, jr)
	}
	return jobRuns, nil
}
