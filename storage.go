package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strings"
	"time"

	"github.com/Kotik2008/stock-price-analyzer/analyzer"
)

const (
	schemaVersion = 1
	variantID     = "V30-stock-prices"
	defaultUnit   = "USD"
	maxInputBytes = 1 << 20 // 1 MiB (1048576 байтів)
)

// Dataset описує строгий JSON-контракт збереженого набору даних.
type Dataset struct {
	SchemaVersion *int      `json:"schemaVersion"`
	Variant       string    `json:"variant"`
	Subject       string    `json:"subject"`
	Unit          string    `json:"unit"`
	Source        string    `json:"source"`
	ObservedAt    string    `json:"observedAt"`
	Seed          *int64    `json:"seed,omitempty"`
	Values        []float64 `json:"values"`
}

func validateDataset(d Dataset) (analyzer.StockSeries, time.Time, error) {
	if d.SchemaVersion == nil || *d.SchemaVersion != schemaVersion {
		return analyzer.StockSeries{}, time.Time{}, fmt.Errorf("непідтримувана або відсутня версія схеми (очікується %d)", schemaVersion)
	}
	if d.Variant != variantID {
		return analyzer.StockSeries{}, time.Time{}, fmt.Errorf("невірний варіант %q (очікується %q)", d.Variant, variantID)
	}
	if strings.TrimSpace(d.Unit) != defaultUnit {
		return analyzer.StockSeries{}, time.Time{}, fmt.Errorf("невірні одиниці вимірювання %q (очікується %q)", d.Unit, defaultUnit)
	}
	if strings.TrimSpace(d.Source) == "" {
		return analyzer.StockSeries{}, time.Time{}, errors.New("відсутнє поле походження даних (source)")
	}
	observed, err := time.Parse(time.RFC3339, d.ObservedAt)
	if err != nil {
		return analyzer.StockSeries{}, time.Time{}, fmt.Errorf("некоректний час observedAt (потрібен RFC 3339): %w", err)
	}
	for i, v := range d.Values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return analyzer.StockSeries{}, time.Time{}, fmt.Errorf("нескінченне або NaN значення на позиції %d", i+1)
		}
	}
	series, err := analyzer.NewStockSeries(d.Subject, d.Values)
	if err != nil {
		return analyzer.StockSeries{}, time.Time{}, err
	}
	return series, observed, nil
}

func loadDatasetFromReader(r io.Reader) (Dataset, error) {
	var d Dataset
	raw, err := io.ReadAll(io.LimitReader(r, maxInputBytes+1))
	if err != nil {
		return d, fmt.Errorf("читання даних: %w", err)
	}
	if len(raw) > maxInputBytes {
		return d, errors.New("розмір JSON перевищує дозволену межу 1 МіB")
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return d, errors.New("JSON-файл порожній")
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&d); err != nil {
		return d, fmt.Errorf("помилка декодування JSON: %w", err)
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return d, errors.New("після JSON-об'єкта дозволено лише пробіли")
	}
	return d, nil
}

func loadDatasetFile(path string) (Dataset, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Dataset{}, fmt.Errorf("відкриття %q: %w", path, err)
	}
	if info.IsDir() {
		return Dataset{}, fmt.Errorf("шлях %q є каталогом, а не файлом", path)
	}
	f, err := os.Open(path)
	if err != nil {
		return Dataset{}, fmt.Errorf("відкриття %q: %w", path, err)
	}
	d, readErr := loadDatasetFromReader(f)
	if err := errors.Join(readErr, f.Close()); err != nil {
		return Dataset{}, err
	}
	return d, nil
}

func encodeDataset(d Dataset) ([]byte, error) {
	buf, err := json.MarshalIndent(d, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("серіалізація JSON: %w", err)
	}
	return append(buf, '\n'), nil
}

func writeNewFile(path string, content []byte) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("створення файла %q (перезапис заборонено): %w", path, err)
	}
	n, writeErr := f.Write(content)
	if writeErr == nil && n != len(content) {
		writeErr = io.ErrShortWrite
	}
	if err := errors.Join(writeErr, f.Close()); err != nil {
		cleanupErr := os.Remove(path)
		return fmt.Errorf("запис %q: %w", path, errors.Join(err, cleanupErr))
	}
	return nil
}
