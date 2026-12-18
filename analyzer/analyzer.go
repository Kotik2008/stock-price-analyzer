package analyzer

import (
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"
)

const (
	MinCount     = 5
	MaxCount     = 100
	MinPrice     = 1.0
	MaxPrice     = 1000.0
	MaxTickerLen = 100
	lowMax       = 50.0
	moderateMax  = 200.0
	highMax      = 500.0
)

// PriceCategory описує предметну категорію ціни акцій.
type PriceCategory string

const (
	CategoryLow      PriceCategory = "Низька (< 50)"
	CategoryModerate PriceCategory = "Помірна (50–199.99)"
	CategoryHigh     PriceCategory = "Висока (200–499.99)"
	CategoryVeryHigh PriceCategory = "Дуже висока (>= 500)"
)

// OrderedCategories задає незмінний порядок виведення категорій.
var OrderedCategories = []PriceCategory{
	CategoryLow,
	CategoryModerate,
	CategoryHigh,
	CategoryVeryHigh,
}

// StockSeries зберігає перевірений набір вхідних даних для аналізу.
type StockSeries struct {
	ticker string
	prices []float64
}

// DuplicateEntry представляє повторювану ціну та її частоту.
type DuplicateEntry struct {
	Price float64
	Count int
}

// AnalysisResult містить похідні результати аналізу набору цін.
type AnalysisResult struct {
	Ticker          string
	Count           int
	Sum             float64
	Min             float64
	Max             float64
	Average         float64
	CategoryCounts  map[PriceCategory]int
	Duplicates      []DuplicateEntry
	Up              int
	Down            int
	Same            int
	MaxPositiveDiff float64
	MaxAbsDiff      float64
	MaxAbsFrom      int
	MaxAbsTo        int
}

// NewStockSeries створює StockSeries із перевіркою предметних інваріантів.
func NewStockSeries(ticker string, prices []float64) (StockSeries, error) {
	cleaned := strings.TrimSpace(ticker)
	if cleaned == "" {
		return StockSeries{}, errors.New("тикер не може бути порожнім")
	}
	if len([]rune(cleaned)) > MaxTickerLen {
		return StockSeries{}, fmt.Errorf("тикер задовгий (максимум %d символів)", MaxTickerLen)
	}
	if len(prices) < MinCount || len(prices) > MaxCount {
		return StockSeries{}, fmt.Errorf("кількість значень %d поза дозволеним діапазоном [%d; %d]", len(prices), MinCount, MaxCount)
	}

	copied := make([]float64, len(prices))
	for i, p := range prices {
		if math.IsNaN(p) || math.IsInf(p, 0) {
			return StockSeries{}, fmt.Errorf("некоректне числове значення на позиції %d", i)
		}
		if p < MinPrice || p > MaxPrice {
			return StockSeries{}, fmt.Errorf("ціна %.2f поза допустимим діапазоном [%.0f; %.0f]", p, MinPrice, MaxPrice)
		}
		copied[i] = p
	}

	return StockSeries{
		ticker: cleaned,
		prices: copied,
	}, nil
}

// Ticker повертає очищений тикер.
func (s StockSeries) Ticker() string {
	return s.ticker
}

// Len повертає кількість цін у наборі.
func (s StockSeries) Len() int {
	return len(s.prices)
}

// Classify визначає категорію однієї ціни акцій.
func Classify(price float64) PriceCategory {
	switch {
	case price < lowMax:
		return CategoryLow
	case price < moderateMax:
		return CategoryModerate
	case price < highMax:
		return CategoryHigh
	default:
		return CategoryVeryHigh
	}
}

// Analyze виконує повний аналіз набору цін: статистику, категорії, повтори та динаміку.
func (s StockSeries) Analyze() AnalysisResult {
	sum := 0.0
	minVal := s.prices[0]
	maxVal := s.prices[0]

	catCounts := make(map[PriceCategory]int, len(OrderedCategories))
	for _, cat := range OrderedCategories {
		catCounts[cat] = 0
	}

	freq := make(map[float64]int)

	for _, p := range s.prices {
		sum += p
		if p < minVal {
			minVal = p
		}
		if p > maxVal {
			maxVal = p
		}
		catCounts[Classify(p)]++
		freq[p]++
	}

	var duplicates []DuplicateEntry
	for price, count := range freq {
		if count > 1 {
			duplicates = append(duplicates, DuplicateEntry{Price: price, Count: count})
		}
	}
	sort.Slice(duplicates, func(i, j int) bool {
		return duplicates[i].Price < duplicates[j].Price
	})

	up, down, same := 0, 0, 0
	maxDiff := 0.0
	maxAbsDiff := s.prices[1] - s.prices[0]
	maxAbsFrom := 1
	maxAbsTo := 2

	for i := 1; i < len(s.prices); i++ {
		diff := s.prices[i] - s.prices[i-1]
		if diff > 0 {
			up++
		} else if diff < 0 {
			down++
		} else {
			same++
		}
		if diff > maxDiff {
			maxDiff = diff
		}
		if math.Abs(diff) > math.Abs(maxAbsDiff) {
			maxAbsDiff = diff
			maxAbsFrom = i
			maxAbsTo = i + 1
		}
	}

	return AnalysisResult{
		Ticker:          s.ticker,
		Count:           len(s.prices),
		Sum:             sum,
		Min:             minVal,
		Max:             maxVal,
		Average:         sum / float64(len(s.prices)),
		CategoryCounts:  catCounts,
		Duplicates:      duplicates,
		Up:              up,
		Down:            down,
		Same:            same,
		MaxPositiveDiff: maxDiff,
		MaxAbsDiff:      maxAbsDiff,
		MaxAbsFrom:      maxAbsFrom,
		MaxAbsTo:        maxAbsTo,
	}
}
