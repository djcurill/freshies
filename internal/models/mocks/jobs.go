package mocks

import (
	"errors"
	"sync"

	"github.com/djcurill/freshies/internal/models"
)

type MockJobModel struct {
	mu         sync.Mutex
	jobConfigs map[int]models.JobConfig
	jobRuns    map[int]models.JobRun
	errs       map[string]error
}

func CreateMockJobModel(jobCfgs ...models.JobConfig) *MockJobModel {
	m := MockJobModel{
		jobConfigs: map[int]models.JobConfig{},
		jobRuns:    map[int]models.JobRun{},
		errs:       map[string]error{},
	}

	for _, j := range jobCfgs {
		m.jobConfigs[j.ID] = j
	}
	return &m
}

var MockJobConfig models.JobConfig = models.JobConfig{
	ID:         1,
	LocationID: 1,
	RunnerKey:  "mock-jobs",
	Name:       "Mock",
	Cron:       "*/5 * * * *",
	Enabled:    true,
	URL:        "https://mock.com",
}

func (mj *MockJobModel) FailOn(method string, err error) {
	mj.mu.Lock()
	defer mj.mu.Unlock()
	mj.errs[method] = err
}

func (mj *MockJobModel) UpsertJobConfig(j models.JobConfig) error {
	mj.mu.Lock()
	defer mj.mu.Unlock()

	if err := mj.errs["UpsertJobConfig"]; err != nil {
		return err
	}

	mj.jobConfigs[j.ID] = j
	return nil
}

func (mj *MockJobModel) UpsertJobConfigs(js []models.JobConfig) error {
	mj.mu.Lock()
	defer mj.mu.Unlock()

	if err := mj.errs["UpsertJobConfigs"]; err != nil {
		return err
	}

	for _, j := range js {
		mj.jobConfigs[j.ID] = j
	}
	return nil
}

func (mj *MockJobModel) GetByJobConfigById(id int) (models.JobConfig, error) {
	mj.mu.Lock()
	defer mj.mu.Unlock()

	if err := mj.errs["GetByJobConfigId"]; err != nil {
		return models.JobConfig{}, err
	}

	jobCfg, ok := mj.jobConfigs[id]
	if !ok {
		return models.JobConfig{}, models.ErrJobConfigNotFound
	}
	return jobCfg, nil
}

func (mj *MockJobModel) GetEnabledJobConfigs() ([]models.JobConfig, error) {
	mj.mu.Lock()
	defer mj.mu.Unlock()

	if err := mj.errs["GetEnabledJobConfigs"]; err != nil {
		return nil, err
	}

	res := []models.JobConfig{}
	for _, jobCfg := range mj.jobConfigs {
		if jobCfg.Enabled {
			res = append(res, jobCfg)
		}
	}
	return res, nil
}

func (mj *MockJobModel) CreateJobRun(j models.JobConfig) (int, error) {
	mj.mu.Lock()
	defer mj.mu.Unlock()

	if err := mj.errs["CreateJobRun"]; err != nil {
		return 0, err
	}

	id := len(mj.jobRuns) - 1
	mj.jobRuns[id] = models.JobRun{ID: id, JobConfigId: j.ID, Status: models.JobStatusScheduled}
	return id, nil
}

func (mj *MockJobModel) UpdateJobRunStatus(id int, status models.JobStatus) error {
	mj.mu.Lock()
	defer mj.mu.Unlock()

	if err := mj.errs["UpdateJobRunStatus"]; err != nil {
		return err
	}

	if jobRun, ok := mj.jobRuns[id]; !ok {
		return errors.New("update job run status: job does not exist")
	} else {
		jobRun.Status = status
		mj.jobRuns[id] = jobRun
	}

	return nil
}

func (mj *MockJobModel) GetScheduledJobRuns() ([]models.JobRun, error) {
	mj.mu.Lock()
	defer mj.mu.Unlock()

	if err := mj.errs["GetScheduledJobRuns"]; err != nil {
		return []models.JobRun{}, err
	}

	jobRuns := []models.JobRun{}
	for _, jr := range mj.jobRuns {
		if jr.Status == models.JobStatusScheduled {
			jobRuns = append(jobRuns, jr)
		}
	}
	return jobRuns, nil
}
