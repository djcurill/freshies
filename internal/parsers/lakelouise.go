package parsers

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// refactor the parser to handle just bytes
type LakeLouiseParser struct{}

func (p *LakeLouiseParser) Parse(body []byte) (ParseResult, error) {
	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		return ParseResult{}, err
	}
	s := doc.Find("div[data-snowfall]").FilterFunction(func(_ int, s *goquery.Selection) bool {
		section := strings.ToLower(strings.TrimSpace(s.Find("h4.obj-title b").Text()))
		return strings.Contains(section, "upper mountain")
	}).First()

	if s.Length() == 0 {
		return ParseResult{}, ErrSnowReportNotFound
	}

	results := ParseResult{}

	s.Find("div.obj-condition-item").EachWithBreak(func(i int, s *goquery.Selection) bool {
		var m Metric

		label := sanitizeString(s.Find("p span.obj-text").Text())

		switch {
		case strings.Contains(label, "24 hours"):
			m = Snowfall24h
		case strings.Contains(label, "base"):
			m = Base
		case strings.Contains(label, "this season"):
			m = Total
		default:
			return true
		}

		var amount float64
		value := sanitizeString(s.Find(`h4[data-switch="c"] strong`).Text())
		if amount, err = strconv.ParseFloat(value, 64); err != nil {
			return false
		}

		results[m] = float64(amount)
		return true
	})

	return results, nil
}
