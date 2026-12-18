package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Kotik2008/stock-price-analyzer/analyzer"
)

const appVersion = "1.0.0"

func printUsage() {
	fmt.Println("Використання:")
	fmt.Println("  go run . analyze <ТИКЕР> <ЦІНА1> <ЦІНА2> ... (від 5 до 100 значень)")
	fmt.Println("  go run . help     - показати цю довідку")
	fmt.Println("  go run . version  - показати версію програми")
	fmt.Println("\nПриклад:")
	fmt.Println("  go run . analyze AAPL 145.5 150.0 148.2 150.0 155.8")
}

func runAnalyze(args []string) int {
	if len(args) < 1+analyzer.MinCount {
		fmt.Fprintf(os.Stderr, "Помилка: потрібно вказати тикер та щонайменше %d цін.\n", analyzer.MinCount)
		printUsage()
		return 1
	}

	ticker := args[0]
	var prices []float64
	for _, raw := range args[1:] {
		normalized := strings.ReplaceAll(strings.TrimSpace(raw), ",", ".")
		val, err := strconv.ParseFloat(normalized, 64)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Помилка: некоректне значення ціни %q.\n", raw)
			return 1
		}
		prices = append(prices, val)
	}

	series, err := analyzer.NewStockSeries(ticker, prices)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Помилка валідації: %v\n", err)
		return 1
	}

	res := series.Analyze()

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
	return 0
}

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch strings.ToLower(os.Args[1]) {
	case "version", "-v", "--version":
		fmt.Printf("stock-price-analyzer v%s\n", appVersion)
	case "help", "-h", "--help":
		printUsage()
	case "analyze":
		os.Exit(runAnalyze(os.Args[2:]))
	default:
		fmt.Fprintf(os.Stderr, "Невідома команда: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}
