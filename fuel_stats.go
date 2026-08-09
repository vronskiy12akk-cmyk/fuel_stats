// fuel_stats.go
package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Refuel struct {
	Date    string  `json:"date"`
	Mileage float64 `json:"mileage"`
	Liters  float64 `json:"liters"`
	Price   float64 `json:"price"`
	Total   float64 `json:"total"`
}

type Car struct {
	Name    string   `json:"name"`
	Model   string   `json:"model"`
	Refuels []Refuel `json:"refuels"`
}

type FuelStats struct {
	Cars map[string]Car `json:"cars"`
}

func NewFuelStats() *FuelStats {
	fs := &FuelStats{Cars: make(map[string]Car)}
	fs.load()
	return fs
}

func (fs *FuelStats) addCar(plate, name, model string) {
	if _, exists := fs.Cars[plate]; exists {
		fmt.Println("Автомобиль с таким номером уже существует.")
		return
	}
	fs.Cars[plate] = Car{Name: name, Model: model, Refuels: []Refuel{}}
	fmt.Printf("Автомобиль %s (%s) добавлен.\n", name, plate)
}

func (fs *FuelStats) addRefuel(plate, date string, mileage, liters, price float64) {
	car, exists := fs.Cars[plate]
	if !exists {
		fmt.Println("Автомобиль не найден.")
		return
	}
	total := liters * price
	refuel := Refuel{Date: date, Mileage: mileage, Liters: liters, Price: price, Total: total}
	car.Refuels = append(car.Refuels, refuel)
	fs.Cars[plate] = car
	fmt.Printf("Заправка добавлена для %s, стоимость %.2f\n", plate, total)
}

func (fs *FuelStats) getStats(plate string) (map[string]interface{}, bool) {
	car, exists := fs.Cars[plate]
	if !exists {
		return nil, false
	}
	refuels := car.Refuels
	if len(refuels) == 0 {
		return map[string]interface{}{"error": "Нет заправок"}, true
	}
	var totalLiters, totalCost float64
	for _, r := range refuels {
		totalLiters += r.Liters
		totalCost += r.Total
	}
	firstMileage := refuels[0].Mileage
	lastMileage := refuels[len(refuels)-1].Mileage
	totalMileage := lastMileage - firstMileage
	avgConsumption := 0.0
	costPerKm := 0.0
	if totalMileage > 0 {
		avgConsumption = totalLiters / totalMileage * 100
		costPerKm = totalCost / totalMileage
	}
	// Месячная статистика
	monthly := make(map[string]struct {
		liters  float64
		mileage float64
		cost    float64
	})
	for i := 1; i < len(refuels); i++ {
		r := refuels[i]
		prev := refuels[i-1]
		monthKey := r.Date[:7] // YYYY-MM
		entry := monthly[monthKey]
		entry.liters += r.Liters
		entry.mileage += r.Mileage - prev.Mileage
		entry.cost += r.Total
		monthly[monthKey] = entry
	}
	monthStats := []map[string]interface{}{}
	for mon, data := range monthly {
		avg := 0.0
		if data.mileage > 0 {
			avg = data.liters / data.mileage * 100
		}
		monthStats = append(monthStats, map[string]interface{}{
			"month":        mon,
			"consumption":  avg,
			"cost":         data.cost,
			"mileage":      data.mileage,
		})
	}
	// Прогноз (простой линейный тренд)
	var forecast interface{} = nil
	if len(monthStats) >= 3 {
		// Упрощённо: берём средний расход за последние 3 месяца
		var sum float64
		count := 0
		for _, m := range monthStats[len(monthStats)-3:] {
			sum += m["consumption"].(float64)
			count++
		}
		if count > 0 {
			forecast = sum / float64(count)
		}
	}
	return map[string]interface{}{
		"total_liters":     totalLiters,
		"total_cost":       totalCost,
		"total_mileage":    totalMileage,
		"avg_consumption":  avgConsumption,
		"cost_per_km":      costPerKm,
		"monthly":          monthStats,
		"forecast":         forecast,
	}, true
}

func (fs *FuelStats) showCars() {
	if len(fs.Cars) == 0 {
		fmt.Println("Нет автомобилей.")
		return
	}
	fmt.Println("\n--- Список автомобилей ---")
	for plate, car := range fs.Cars {
		var totalLiters, totalCost float64
		var lastMileage float64
		for _, r := range car.Refuels {
			totalLiters += r.Liters
			totalCost += r.Total
			lastMileage = r.Mileage
		}
		fmt.Printf("%s: %s %s, заправок: %d, литров: %.1f, стоимость: %.2f, пробег: %.0f\n",
			plate, car.Name, car.Model, len(car.Refuels), totalLiters, totalCost, lastMileage)
	}
}

func (fs *FuelStats) showStats(plate string) {
	stats, ok := fs.getStats(plate)
	if !ok {
		fmt.Println("Автомобиль не найден.")
		return
	}
	if err, exists := stats["error"]; exists {
		fmt.Println(err)
		return
	}
	fmt.Printf("\n--- Статистика для %s ---\n", plate)
	fmt.Printf("Общий пробег: %.2f км\n", stats["total_mileage"].(float64))
	fmt.Printf("Всего литров: %.2f\n", stats["total_liters"].(float64))
	fmt.Printf("Общая стоимость: %.2f\n", stats["total_cost"].(float64))
	fmt.Printf("Средний расход: %.2f л/100км\n", stats["avg_consumption"].(float64))
	fmt.Printf("Стоимость 1 км: %.2f\n", stats["cost_per_km"].(float64))
	if monthly, ok := stats["monthly"].([]map[string]interface{}); ok && len(monthly) > 0 {
		fmt.Println("\nРасход по месяцам:")
		fmt.Println("Месяц    л/100км  Стоимость  Пробег")
		for _, m := range monthly {
			fmt.Printf("%s  %6.2f   %8.2f  %6.0f\n",
				m["month"], m["consumption"].(float64), m["cost"].(float64), m["mileage"].(float64))
		}
	}
	if forecast, ok := stats["forecast"]; ok && forecast != nil {
		fmt.Printf("Прогноз расхода на следующий месяц: %.2f л/100км\n", forecast.(float64))
	}
}

func (fs *FuelStats) compareCars() {
	if len(fs.Cars) == 0 {
		fmt.Println("Нет автомобилей.")
		return
	}
	fmt.Println("\n--- Сравнение автомобилей ---")
	fmt.Printf("%-12s %8s %8s %10s %8s %8s\n", "Авто", "Пробег", "Литры", "Стоимость", "Расход", "Цена/км")
	for plate := range fs.Cars {
		stats, ok := fs.getStats(plate)
		if !ok || stats["error"] != nil {
			continue
		}
		fmt.Printf("%-12s %8.0f %8.1f %10.2f %8.2f %8.2f\n",
			plate,
			stats["total_mileage"].(float64),
			stats["total_liters"].(float64),
			stats["total_cost"].(float64),
			stats["avg_consumption"].(float64),
			stats["cost_per_km"].(float64))
	}
}

func (fs *FuelStats) exportCSV(filename string) {
	file, err := os.Create(filename)
	if err != nil {
		fmt.Println("Ошибка создания файла:", err)
		return
	}
	defer file.Close()
	writer := bufio.NewWriter(file)
	writer.WriteString("Plate,Name,Model,Date,Mileage,Liters,Price,Total\n")
	for plate, car := range fs.Cars {
		for _, r := range car.Refuels {
			line := fmt.Sprintf("%s,%s,%s,%s,%.2f,%.2f,%.2f,%.2f\n",
				plate, car.Name, car.Model, r.Date, r.Mileage, r.Liters, r.Price, r.Total)
			writer.WriteString(line)
		}
	}
	writer.Flush()
	fmt.Printf("Отчёт экспортирован в %s\n", filename)
}

func (fs *FuelStats) save() {
	data, err := json.MarshalIndent(fs.Cars, "", "  ")
	if err != nil {
		fmt.Println("Ошибка сохранения:", err)
		return
	}
	os.WriteFile("fuel_data.json", data, 0644)
	fmt.Println("Данные сохранены.")
}

func (fs *FuelStats) load() {
	data, err := os.ReadFile("fuel_data.json")
	if err != nil {
		return
	}
	err = json.Unmarshal(data, &fs.Cars)
	if err != nil {
		fmt.Println("Ошибка загрузки:", err)
	}
	fmt.Println("Данные загружены.")
}

func main() {
	app := NewFuelStats()
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Println("\n=== Учет топлива (статистика расхода) ===")
		fmt.Println("1. Добавить автомобиль")
		fmt.Println("2. Добавить заправку")
		fmt.Println("3. Список автомобилей")
		fmt.Println("4. Статистика по автомобилю")
		fmt.Println("5. Сравнение автомобилей")
		fmt.Println("6. Экспорт отчёта (CSV)")
		fmt.Println("7. Сохранить данные")
		fmt.Println("8. Загрузить данные")
		fmt.Println("9. Выход")
		fmt.Print("Выберите действие: ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fmt.Print("Госномер: ")
			plate, _ := reader.ReadString('\n')
			plate = strings.TrimSpace(plate)
			fmt.Print("Марка: ")
			name, _ := reader.ReadString('\n')
			name = strings.TrimSpace(name)
			fmt.Print("Модель: ")
			model, _ := reader.ReadString('\n')
			model = strings.TrimSpace(model)
			app.addCar(plate, name, model)
		case "2":
			fmt.Print("Госномер: ")
			plate, _ := reader.ReadString('\n')
			plate = strings.TrimSpace(plate)
			fmt.Print("Дата (ГГГГ-ММ-ДД): ")
			date, _ := reader.ReadString('\n')
			date = strings.TrimSpace(date)
			fmt.Print("Пробег (км): ")
			mileageStr, _ := reader.ReadString('\n')
			mileage, _ := strconv.ParseFloat(strings.TrimSpace(mileageStr), 64)
			fmt.Print("Количество литров: ")
			litersStr, _ := reader.ReadString('\n')
			liters, _ := strconv.ParseFloat(strings.TrimSpace(litersStr), 64)
			fmt.Print("Цена за литр: ")
			priceStr, _ := reader.ReadString('\n')
			price, _ := strconv.ParseFloat(strings.TrimSpace(priceStr), 64)
			app.addRefuel(plate, date, mileage, liters, price)
		case "3":
			app.showCars()
		case "4":
			fmt.Print("Госномер: ")
			plate, _ := reader.ReadString('\n')
			plate = strings.TrimSpace(plate)
			app.showStats(plate)
		case "5":
			app.compareCars()
		case "6":
			app.exportCSV("report.csv")
		case "7":
			app.save()
		case "8":
			app.load()
		case "9":
			fmt.Println("До свидания!")
			return
		default:
			fmt.Println("Неверный выбор.")
		}
	}
}
