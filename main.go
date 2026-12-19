package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Kotik2008/stock-price-analyzer/analyzer"
)

const (
	appVersion      = "2.0.0"
	defaultInput    = "dataset.json"
	defaultTemplate = "report.tmpl.html"
)

type generatorFunc func(count int, seed *int64) []float64

func defaultGenerator(count int, seed *int64) []float64 {
	var r *rand.Rand
	if seed != nil {
		r = rand.New(rand.NewSource(*seed))
	} else {
		r = rand.New(rand.NewSource(time.Now().UnixNano()))
	}
	prices := make([]float64, count)
	for i := 0; i < count; i++ {
		val := 10.0 + r.Float64()*600.0
		prices[i] = math.Round(val*100) / 100
	}
	return prices
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "Використання:")
	fmt.Fprintln(w, "  analyze --mode online --count N --subject TICKER [--seed S] [--save PATH] [--report PATH]")
	fmt.Fprintln(w, "  analyze --mode offline [--input PATH] [--report PATH]")
	fmt.Fprintln(w, "  help     - показати довідку")
	fmt.Fprintln(w, "  version  - показати версію програми")
	fmt.Fprintln(w, "\nТиповий шлях для offline: dataset.json (від поточного каталогу). Перезапис наявних файлів заборонено.")
}

func printConsoleResult(res analyzer.AnalysisResult) {
	fmt.Printf("=== Аналіз цін акцій: %s ===\n", res.Ticker)
	fmt.Printf("Кількість значень: %d\n", res.Count)
	fmt.Printf("Сума: %.2f USD | Середнє: %.2f USD\n", res.Sum, res.Average)
	fmt.Printf("Мінімум: %.2f USD | Максимум: %.2f USD\n", res.Min, res.Max)

	fmt.Println("\n--- Категорії цін ---")
	for _, cat := range analyzer.OrderedCategories {
		fmt.Printf("%s: %d\n", cat, res.CategoryCounts[cat])
	}

	fmt.Println("\n--- Повторювані ціни ---")
	if len(res.Duplicates) == 0 {
		fmt.Println("Повторів не знайдено.")
	} else {
		for _, dup := range res.Duplicates {
			fmt.Printf("Ціна %.2f USD – %d раз(ів)\n", dup.Price, dup.Count)
		}
	}

	fmt.Printf("\nДинаміка: зростання %d, зниження %d, без змін %d (макс. ріст: %.2f USD)\n",
		res.Up, res.Down, res.Same, res.MaxPositiveDiff)
	fmt.Printf("Найбільша за модулем зміна: від спостереження %d до %d (%+.2f USD)\n",
		res.MaxAbsFrom, res.MaxAbsTo, res.MaxAbsDiff)
}

func runAnalyzeCLI(args []string, gen generatorFunc, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("analyze", flag.ContinueOnError)
	fs.SetOutput(stderr)

	mode := fs.String("mode", "online", "режим роботи: online або offline")
	count := fs.Int("count", 0, "кількість значень (5-100, лише online)")
	subject := fs.String("subject", "", "біржовий тикер (лише online)")
	seed := fs.Int64("seed", 0, "необов'язковий seed генератора (лише online)")
	savePath := fs.String("save", "", "шлях для збереження нового JSON (лише online)")
	inputPath := fs.String("input", defaultInput, "шлях до JSON для offline")
	reportPath := fs.String("report", "", "шлях для нового HTML-звіту")
	tmplPath := fs.String("template", defaultTemplate, "шлях до HTML-шаблону")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printUsage(stdout)
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "Помилка CLI: зайві позиційні аргументи не підтримуються.")
		return 2
	}

	seen := map[string]bool{}
	fs.Visit(func(f *flag.Flag) { seen[f.Name] = true })

	runMode := strings.ToLower(strings.TrimSpace(*mode))
	if runMode != "online" && runMode != "offline" {
		fmt.Fprintf(stderr, "Помилка CLI: невідомий режим %q (дозволено online або offline).\n", *mode)
		return 2
	}
	if seen["report"] && strings.TrimSpace(*reportPath) == "" {
		fmt.Fprintln(stderr, "Помилка CLI: шлях --report не може бути порожнім.")
		return 2
	}
	if seen["template"] && strings.TrimSpace(*tmplPath) == "" {
		fmt.Fprintln(stderr, "Помилка CLI: шлях --template не може бути порожнім.")
		return 2
	}

	var (
		data     Dataset
		series   analyzer.StockSeries
		observed time.Time
		err      error
	)

	if runMode == "online" {
		if seen["input"] {
			fmt.Fprintln(stderr, "Помилка CLI: прапорець --input заборонений у режимі online.")
			return 2
		}
		if seen["save"] && strings.TrimSpace(*savePath) == "" {
			fmt.Fprintln(stderr, "Помилка CLI: шлях --save не може бути порожнім.")
			return 2
		}
		if seen["save"] && seen["report"] {
			absSave, _ := filepath.Abs(*savePath)
			absRep, _ := filepath.Abs(*reportPath)
			if absSave == absRep {
				fmt.Fprintln(stderr, "Помилка CLI: --save і --report не можуть вказувати на той самий файл.")
				return 2
			}
		}
		if *count < analyzer.MinCount || *count > analyzer.MaxCount {
			fmt.Fprintf(stderr, "Помилка CLI: --count має бути в межах [%d; %d].\n", analyzer.MinCount, analyzer.MaxCount)
			return 2
		}
		if strings.TrimSpace(*subject) == "" {
			fmt.Fprintln(stderr, "Помилка CLI: --subject є обов'язковим і не може бути порожнім.")
			return 2
		}

		var seedPtr *int64
		if seen["seed"] {
			v := *seed
			seedPtr = &v
		}
		ver := schemaVersion
		observed = time.Now().UTC()
		data = Dataset{
			SchemaVersion: &ver,
			Variant:       variantID,
			Subject:       strings.TrimSpace(*subject),
			Unit:          defaultUnit,
			Source:        "generator",
			ObservedAt:    observed.Format(time.RFC3339),
			Seed:          seedPtr,
			Values:        gen(*count, seedPtr),
		}
		series, observed, err = validateDataset(data)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка даних: %v\n", err)
			return 1
		}
	} else {
		if seen["count"] || seen["subject"] || seen["seed"] || seen["save"] {
			fmt.Fprintln(stderr, "Помилка CLI: у режимі offline заборонені --count, --subject, --seed і --save.")
			return 2
		}
		if seen["input"] && strings.TrimSpace(*inputPath) == "" {
			fmt.Fprintln(stderr, "Помилка CLI: шлях --input не може бути порожнім.")
			return 2
		}
		data, err = loadDatasetFile(*inputPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка читання JSON: %v\n", err)
			return 1
		}
		series, observed, err = validateDataset(data)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка валідації JSON: %v\n", err)
			return 1
		}
	}

	res := series.Analyze()

	var jsonBytes, htmlBytes []byte
	if runMode == "online" && seen["save"] {
		jsonBytes, err = encodeDataset(data)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка підготовки JSON: %v\n", err)
			return 1
		}
	}
	if seen["report"] {
		rawTmpl, err := os.ReadFile(*tmplPath)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка читання шаблону %q: %v\n", *tmplPath, err)
			return 1
		}
		view := buildReportView(data, observed, runMode, time.Now(), res)
		htmlBytes, err = renderReportHTML(string(rawTmpl), view)
		if err != nil {
			fmt.Fprintf(stderr, "Помилка формування HTML: %v\n", err)
			return 1
		}
	}

	if runMode == "online" && seen["save"] {
		if err := writeNewFile(*savePath, jsonBytes); err != nil {
			fmt.Fprintf(stderr, "Помилка запису JSON: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "JSON збережено: %s\n", *savePath)
	}
	if seen["report"] {
		if err := writeNewFile(*reportPath, htmlBytes); err != nil {
			if runMode == "online" && seen["save"] {
				fmt.Fprintf(stderr, "Увага: JSON уже створено (%s), але HTML не записано: %v\n", *savePath, err)
			} else {
				fmt.Fprintf(stderr, "Помилка запису HTML: %v\n", err)
			}
			return 1
		}
		fmt.Fprintf(stdout, "HTML-звіт створено: %s\n", *reportPath)
	}

	printConsoleResult(res)
	return 0
}

type MovementChange struct {
	From  int     `json:"from"`
	To    int     `json:"to"`
	Delta float64 `json:"delta"`
}

type MovementReport struct {
	Subject       string          `json:"subject"`
	Unit          string          `json:"unit"`
	Up            int             `json:"up"`
	Down          int             `json:"down"`
	Unchanged     int             `json:"unchanged"`
	LargestChange *MovementChange `json:"largest_change"`
}

func buildMovementReport(d Dataset, res analyzer.AnalysisResult) MovementReport {
	var largest *MovementChange
	if res.MaxAbsDiff != 0 {
		largest = &MovementChange{
			From:  res.MaxAbsFrom,
			To:    res.MaxAbsTo,
			Delta: res.MaxAbsDiff,
		}
	}
	return MovementReport{
		Subject:       res.Ticker,
		Unit:          d.Unit,
		Up:            res.Up,
		Down:          res.Down,
		Unchanged:     res.Same,
		LargestChange: largest,
	}
}

func runExportMovementCLI(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("export-movement", flag.ContinueOnError)
	fs.SetOutput(stderr)

	inputPath := fs.String("input", defaultInput, "шлях до JSON-файла з даними")
	outputPath := fs.String("output", "", "шлях для нового JSON-звіту динаміки")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			printUsage(stdout)
			return 0
		}
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintln(stderr, "Помилка CLI: зайві позиційні аргументи не підтримуються.")
		return 2
	}
	if strings.TrimSpace(*inputPath) == "" {
		fmt.Fprintln(stderr, "Помилка CLI: шлях --input не може бути порожнім.")
		return 2
	}
	if strings.TrimSpace(*outputPath) == "" {
		fmt.Fprintln(stderr, "Помилка CLI: прапорець --output є обов'язковим і не може бути порожнім.")
		return 2
	}

	data, err := loadDatasetFile(*inputPath)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка читання JSON: %v\n", err)
		return 1
	}
	series, _, err := validateDataset(data)
	if err != nil {
		fmt.Fprintf(stderr, "Помилка валідації JSON: %v\n", err)
		return 1
	}

	res := series.Analyze()
	report := buildMovementReport(data, res)

	buf, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintf(stderr, "Помилка серіалізації JSON: %v\n", err)
		return 1
	}
	buf = append(buf, '\n')

	if err := writeNewFile(*outputPath, buf); err != nil {
		fmt.Fprintf(stderr, "Помилка запису JSON: %v\n", err)
		return 1
	}

	fmt.Fprintf(stdout, "Звіт динаміки збережено: %s\n", *outputPath)
	return 0
}
func main() {
	if len(os.Args) < 2 {
		printUsage(os.Stdout)
		os.Exit(1)
	}
	switch strings.ToLower(os.Args[1]) {
	case "version", "-v", "--version":
		fmt.Printf("stock-price-analyzer v%s\n", appVersion)
	case "help", "-h", "--help":
		printUsage(os.Stdout)
	case "analyze":
		os.Exit(runAnalyzeCLI(os.Args[2:], defaultGenerator, os.Stdout, os.Stderr))
	case "export-movement":
		os.Exit(runExportMovementCLI(os.Args[2:], os.Stdout, os.Stderr))
	default:
		fmt.Fprintf(os.Stderr, "Невідома команда: %s\n", os.Args[1])
		printUsage(os.Stdout)
		os.Exit(1)
	}
}
