package jobs

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/djcurill/freshies/internal/models"
	"github.com/djcurill/freshies/internal/parsers"
)

var snowReportFields = []parsers.Metric{parsers.Snowfall24h, parsers.Base, parsers.Total}

func validateParseResults(r parsers.ParseResult) error {
	for _, m := range snowReportFields {
		if _, ok := r[m]; !ok {
			return fmt.Errorf("missing snow report field: %s", string(m))
		}
	}
	return nil
}

// SnowReportJob fetches a page and parses it.
type SnowReportJob struct {
	Client  *http.Client
	Parser  parsers.Parser
	Resorts *models.ResortModel
}

func (j *SnowReportJob) Run(ctx context.Context, cfg models.JobConfig) error {
	body, err := j.fetch(ctx, cfg.URL)
	if err != nil {
		return fmt.Errorf("fetch %s: %w", cfg.Name, err)
	}

	results, err := j.Parser.Parse(body)
	fmt.Println(results)
	if err != nil {
		return fmt.Errorf("parse %s: %w", cfg.Name, err)
	}
	err = validateParseResults(results)
	if err != nil {
		return fmt.Errorf("invalid job result %s: %w", cfg.Name, err)
	}

	resortConditions := models.ResortSnowReport{
		LocationID:    cfg.LocationID,
		BaseDepth:     int(results[parsers.Base]),
		TotalSnowfall: int(results[parsers.Total]),
		Snowfall24h:   int(results[parsers.Snowfall24h]),
	}

	fmt.Println(resortConditions)

	_, err = j.Resorts.Insert(resortConditions)
	if err != nil {
		return fmt.Errorf("insert resort conditions: %w", err)
	}

	return nil
}

func (j *SnowReportJob) fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	res, err := j.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	return io.ReadAll(res.Body)
}
