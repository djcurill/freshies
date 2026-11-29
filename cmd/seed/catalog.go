package main

import (
	"github.com/djcurill/freshies/internal/jobs"
	"github.com/djcurill/freshies/internal/models"
)

// entry pairs a location with the jobs that run for it.
// IDs stay zero here. The seed fills them in.
type entry struct {
	Location models.Location
	Jobs     []models.JobConfig
}

var catalog = []entry{
	{
		Location: models.NewResort("Lake Louise", "lake-louise", "https://www.skilouise.com/snow-conditions/"),
		Jobs: []models.JobConfig{
			{Name: jobs.LakeLouise, Cron: "*/5 * * * *", Enabled: true},
		},
	},
	{Location: models.NewResort("Banff Sunshine", "sunshine", "https://www.skibanff.com/the-mountain/mountain-report/current-conditions")},
	{Location: models.NewResort("Fernie Alpine Resort", "fernie", "https://skifernie.com/conditions/snow-report/")},
	{Location: models.NewResort("Kicking Horse Resort", "kicking-horse", "https://kickinghorseresort.com/conditions/snow-report")},
	{Location: models.NewResort("Revelstoke Mountain Resort", "revelstoke", "https://www.revelstokemountainresort.com/mountain/conditions/snow-report/")},
}
