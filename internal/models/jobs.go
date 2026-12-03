package models

import (
	"database/sql"
	"errors"
	"fmt"
)

type JobConfig struct {
	ID         int
	LocationID int
	RunnerKey  string
	Name       string
	Cron       string
	Enabled    bool
	URL        string // from the joined location, not stored on jobs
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

func (jm *JobModel) Upsert(j JobConfig) error {
	_, err := upsertJobConfig(jm.DB, j)
	return err
}

func (jm *JobModel) UpsertMany(js []JobConfig) error {
	return withTx(jm.DB, func(tx *sql.Tx) error {
		for _, j := range js {
			if _, err := upsertJobConfig(tx, j); err != nil {
				return fmt.Errorf("upsert error %q: %w", j.Name, err)
			}
		}
		return nil
	})
}

func (jm *JobModel) GetAll() ([]JobConfig, error) {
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

func (jm *JobModel) GetByJobId(id int) (JobConfig, error) {
	stmt := `select j.id, j.location_id, j.name, j.runner_key, j.cron, j.enabled, l.url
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
