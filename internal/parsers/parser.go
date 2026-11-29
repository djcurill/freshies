package parsers

type Metric string
type ParseResult map[Metric]float64

const (
	Snowfall24h Metric = "Snowfall24h"
	Base        Metric = "Base"
	Total       Metric = "Total"
)

type Parser interface {
	Parse(body []byte) (ParseResult, error)
}
