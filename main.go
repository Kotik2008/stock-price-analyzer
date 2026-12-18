package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/compilyator/VNTU_GoLang/labs/Lab2Data/stockprices"
)

func main() {
	// 1. Інформація про варіант
	fmt.Println("=== Варіант 30. Ціни закриття акцій ===")
	fmt.Println("Показник: денна ціна закриття (USD)")
	fmt.Println("Допустимий діапазон: 1.00 - 1000.00 USD")
	fmt.Println("Категорії: низька (< 50), помірна (50-199.99), висока (200-499.99), дуже висока (>= 500)")
	fmt.Println("Примітка: дані є навчальними та не є інвестиційною рекомендацією.")
	fmt.Println()

	reader := bufio.NewReader(os.Stdin)

	// 2. Введення та перевірка кількості (від 5 до 100)
	var count int
	for {
		fmt.Print("Введіть кількість спостережень (від 5 до 100): ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		num, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Помилка формату: потрібно ввести ціле число.")
			continue
		}
		if num < 5 || num > 100 {
			fmt.Println("Помилка діапазону: число має бути від 5 до 100.")
			continue
		}
		count = num
		break
	}

	// 3. Введення та перевірка тикера (непорожній рядок)
	var ticker string
	for {
		fmt.Print("Введіть біржовий тикер (наприклад, AAPL): ")
		input, _ := reader.ReadString('\n')
		ticker = strings.TrimSpace(input)

		if ticker == "" {
			fmt.Println("Помилка: тикер не може бути порожнім.")
			continue
		}
		break
	}

	// 4. Отримання даних із навчального пакета та перевірка помилки
	values, err := stockprices.Generate(count, ticker)
	if err != nil {
		fmt.Println("Помилка генератора:", err)
		return
	}

	// 5. Перевірка кількості та діапазону значень (1 - 1000 USD)
	if len(values) != count {
		fmt.Printf("Помилка: очікувалося %d значень, отримано %d\n", count, len(values))
		return
	}
	for i, v := range values {
		if v < 1.0 || v > 1000.0 {
			fmt.Printf("Помилка: значення [%d] = %.2f виходить за межі 1-1000 USD\n", i, v)
			return
		}
	}

	// 6. Виведення отриманого зрізу
	fmt.Printf("\nОтримані ціни закриття для тикера %s (USD):\n", ticker)
	for i, v := range values {
		if i > 0 {
			fmt.Print(", ")
		}
		fmt.Printf("%.2f", v)
	}
	fmt.Println()

	// 7. Статистика (сума, мін, макс, середнє) та підрахунок категорій
	sum := 0.0
	minVal := values[0]
	maxVal := values[0]
	categories := make(map[string]int)

	for _, v := range values {
		sum += v
		if v < minVal {
			minVal = v
		}
		if v > maxVal {
			maxVal = v
		}

		switch {
		case v < 50.0:
			categories["низька"]++
		case v < 200.0:
			categories["помірна"]++
		case v < 500.0:
			categories["висока"]++
		default:
			categories["дуже висока"]++
		}
	}

	avg := sum / float64(len(values))

	fmt.Println("\n--- Статистика ---")
	fmt.Printf("Кількість значень: %d\n", len(values))
	fmt.Printf("Сума: %.2f USD\n", sum)
	fmt.Printf("Мінімум: %.2f USD\n", minVal)
	fmt.Printf("Максимум: %.2f USD\n", maxVal)
	fmt.Printf("Середнє: %.2f USD\n", avg)

	// 8. Виведення категорій у стабільному порядку
	fmt.Println("\n--- Категорії цін ---")
	order := []string{"низька", "помірна", "висока", "дуже висока"}
	for _, cat := range order {
		fmt.Printf("%s: %d\n", cat, categories[cat])
	}

	// 9. Пошук повторів Спосіб 1: вкладені цикли O(n^2)
	fmt.Println("\n--- Повтори (Спосіб 1: попарне порівняння) ---")
	var dupOrder []float64
	seenPair := make(map[float64]bool)

	for i := 0; i < len(values)-1; i++ {
		for j := i + 1; j < len(values); j++ {
			if values[i] == values[j] {
				if !seenPair[values[i]] {
					seenPair[values[i]] = true
					dupOrder = append(dupOrder, values[i])
				}
				break
			}
		}
	}

	if len(dupOrder) == 0 {
		fmt.Println("Повторів не знайдено.")
	} else {
		for _, v := range dupOrder {
			fmt.Printf("Ціна %.2f USD зустрічається кілька разів\n", v)
		}
	}

	// 10. Пошук повторів Спосіб 2: частотний map O(n)
	fmt.Println("\n--- Повтори (Спосіб 2: частотний map) ---")
	freq := make(map[float64]int)
	for _, v := range values {
		freq[v]++
	}

	foundMap := false
	printedMap := make(map[float64]bool)
	for _, v := range values {
		if freq[v] > 1 && !printedMap[v] {
			fmt.Printf("Ціна %.2f USD — %d раз(ів)\n", v, freq[v])
			printedMap[v] = true
			foundMap = true
		}
	}
	if !foundMap {
		fmt.Println("Повторів не знайдено.")
	}
}
