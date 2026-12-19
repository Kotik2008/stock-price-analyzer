package main

import (
	"bytes"
	"fmt"
	"html/template"
	"time"

	"github.com/Kotik2008/stock-price-analyzer/analyzer"
)

type CategoryRow struct {
	Name  string
	Count int
}

type ValueRow struct {
	Index    int
	Price    float64
	Category string
}

type ReportView struct {
	Title           string
	Subject         string
	Unit            string
	Source          string
	RunMode         string
	ObservedAt      string
	GeneratedAt     string
	Count           int
	Sum             float64
	Average         float64
	Min             float64
	Max             float64
	Up              int
	Down            int
	Same            int
	MaxPositiveDiff float64
	MaxAbsDiff      float64
	MaxAbsFrom      int
	MaxAbsTo        int
	Categories      []CategoryRow
	Duplicates      []analyzer.DuplicateEntry
	Rows            []ValueRow
}

func buildReportView(d Dataset, observed time.Time, runMode string, generatedAt time.Time, res analyzer.AnalysisResult) ReportView {
	cats := make([]CategoryRow, 0, len(analyzer.OrderedCategories))
	for _, c := range analyzer.OrderedCategories {
		cats = append(cats, CategoryRow{Name: string(c), Count: res.CategoryCounts[c]})
	}
	rows := make([]ValueRow, 0, len(d.Values))
	for i, p := range d.Values {
		rows = append(rows, ValueRow{
			Index:    i + 1,
			Price:    p,
			Category: string(analyzer.Classify(p)),
		})
	}
	return ReportView{
		Title:           "Аналіз цін закриття акцій",
		Subject:         res.Ticker,
		Unit:            d.Unit,
		Source:          d.Source,
		RunMode:         runMode,
		ObservedAt:      observed.Format(time.RFC3339),
		GeneratedAt:     generatedAt.UTC().Format(time.RFC3339),
		Count:           res.Count,
		Sum:             res.Sum,
		Average:         res.Average,
		Min:             res.Min,
		Max:             res.Max,
		Up:              res.Up,
		Down:            res.Down,
		Same:            res.Same,
		MaxPositiveDiff: res.MaxPositiveDiff,
		MaxAbsDiff:      res.MaxAbsDiff,
		MaxAbsFrom:      res.MaxAbsFrom,
		MaxAbsTo:        res.MaxAbsTo,
		Categories:      cats,
		Duplicates:      res.Duplicates,
		Rows:            rows,
	}
}

func renderReportHTML(tmplSource string, view ReportView) ([]byte, error) {
	tmpl, err := template.New("report").Option("missingkey=error").Parse(tmplSource)
	if err != nil {
		return nil, fmt.Errorf("розбір HTML-шаблону: %w", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, view); err != nil {
		return nil, fmt.Errorf("виконання HTML-шаблону: %w", err)
	}
	return buf.Bytes(), nil
}
