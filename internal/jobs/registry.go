package jobs

import (
	"database/sql"
	"net/http"

	"github.com/djcurill/freshies/internal/models"
	"github.com/djcurill/freshies/internal/parsers"
)

const (
	LakeLouise = "lake-louise"
)

func NewRegistry(client *http.Client, conn *sql.DB) map[string]JobRunner {
	return map[string]JobRunner{
		LakeLouise: &SnowReportJob{Client: client, Parser: &parsers.LakeLouiseParser{}, Resorts: &models.ResortModel{DB: conn}},
	}
}
