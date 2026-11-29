package models

import (
	"database/sql"
	"time"
)

type ResortSnowMeasurement struct {
	BaseDepth     int
	Snowfall24h   int
	TotalSnowfall int
}

type ResortSnowReport struct {
	ID            int
	LocationID    int
	ScrapedAt     time.Time
	BaseDepth     int
	Snowfall24h   int
	TotalSnowfall int
}

type ResortModel struct {
	DB *sql.DB
}

func (rm *ResortModel) Insert(report ResortSnowReport) (int, error) {
	stmt := `insert into snow_reports (location_id, base_depth, snowfall_24h, total_snowfall) values
		($1, $2, $3, $4) returning id`

	var id int

	err := rm.DB.QueryRow(stmt, report.LocationID, report.BaseDepth, report.Snowfall24h, report.TotalSnowfall).Scan(&id)

	if err != nil {
		return 0, err
	}
	return id, err
}
