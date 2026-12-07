package jobs

import (
	"database/sql"
	"net/http"

	"github.com/djcurill/freshies/internal/models"
	"github.com/djcurill/freshies/internal/parsers"
)

type JobRunnerKey string
type JobRegistry map[JobRunnerKey]JobRunner

const (
	LakeLouise  JobRunnerKey = "lake-louise"
	DummyJobKey JobRunnerKey = "dummy-job"
)

func NewRegistry(client *http.Client, conn *sql.DB) JobRegistry {
	return map[JobRunnerKey]JobRunner{
		LakeLouise:  &SnowReportJob{Client: client, Parser: &parsers.LakeLouiseParser{}, Resorts: &models.ResortModel{DB: conn}},
		DummyJobKey: &DummyJob{},
	}
}
