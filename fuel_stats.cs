// fuel_stats.cs
using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using Newtonsoft.Json;

class Refuel
{
    public string Date { get; set; }
    public double Mileage { get; set; }
    public double Liters { get; set; }
    public double Price { get; set; }
    public double Total { get; set; }
}

class Car
{
    public string Name { get; set; }
    public string Model { get; set; }
    public List<Refuel> Refuels { get; set; } = new List<Refuel>();
}

class FuelStats
{
    private Dictionary<string, Car> cars = new Dictionary<string, Car>();
    private const string DataFile = "fuel_data.json";

    public FuelStats() => Load();

    public void AddCar(string plate, string name, string model)
    {
        if (cars.ContainsKey(plate))
        {
            Console.WriteLine("Автомобиль с таким номером уже существует.");
            return;
        }
        cars[plate] = new Car { Name = name, Model = model };
        Console.WriteLine($"Автомобиль {name} ({plate}) добавлен.");
    }

    public void AddRefuel(string plate, string date, double mileage, double liters, double price)
    {
        if (!cars.TryGetValue(plate, out Car car))
        {
            Console.WriteLine("Автомобиль не найден.");
            return;
        }
        var refuel = new Refuel { Date = date, Mileage = mileage, Liters = liters, Price = price, Total = liters * price };
        car.Refuels.Add(refuel);
        Console.WriteLine($"Заправка добавлена для {plate}, стоимость {refuel.Total:F2}");
    }

    private Dictionary<string, object> GetStats(string plate)
    {
        if (!cars.TryGetValue(plate, out Car car)) return null;
        var refuels = car.Refuels;
        if (refuels.Count == 0) return new Dictionary<string, object> { ["error"] = "Нет заправок" };
        double totalLiters = refuels.Sum(r => r.Liters);
        double totalCost = refuels.Sum(r => r.Total);
        double totalMileage = refuels.Last().Mileage - refuels.First().Mileage;
        double avgConsumption = totalMileage > 0 ? totalLiters / totalMileage * 100 : 0;
        double costPerKm = totalMileage > 0 ? totalCost / totalMileage : 0;
        return new Dictionary<string, object>
        {
            ["total_liters"] = totalLiters,
            ["total_cost"] = totalCost,
            ["total_mileage"] = totalMileage,
            ["avg_consumption"] = avgConsumption,
            ["cost_per_km"] = costPerKm
        };
    }

    public void ShowCars()
    {
        if (cars.Count == 0)
        {
            Console.WriteLine("Нет автомобилей.");
            return;
        }
        Console.WriteLine("\n--- Список автомобилей ---");
        foreach (var kv in cars)
        {
            string plate = kv.Key;
            Car car = kv.Value;
            double totalLiters = car.Refuels.Sum(r => r.Liters);
            double totalCost = car.Refuels.Sum(r => r.Total);
            double lastMileage = car.Refuels.LastOrDefault()?.Mileage ?? 0;
            Console.WriteLine($"{plate}: {car.Name} {car.Model}, заправок: {car.Refuels.Count}, литров: {totalLiters:F1}, стоимость: {totalCost:F2}, пробег: {lastMileage:F0}");
        }
    }

    public void ShowStats(string plate)
    {
        var stats = GetStats(plate);
        if (stats == null)
        {
            Console.WriteLine("Автомобиль не найден.");
            return;
        }
        if (stats.ContainsKey("error"))
        {
            Console.WriteLine(stats["error"]);
            return;
        }
        Console.WriteLine($"\n--- Статистика для {plate} ---");
        Console.WriteLine($"Общий пробег: {stats["total_mileage"]:F2} км");
        Console.WriteLine($"Всего литров: {stats["total_liters"]:F2}");
        Console.WriteLine($"Общая стоимость: {stats["total_cost"]:F2}");
        Console.WriteLine($"Средний расход: {stats["avg_consumption"]:F2} л/100км");
        Console.WriteLine($"Стоимость 1 км: {stats["cost_per_km"]:F2}");
    }

    public void CompareCars()
    {
        if (cars.Count == 0)
        {
            Console.WriteLine("Нет автомобилей.");
            return;
        }
        Console.WriteLine("\n--- Сравнение автомобилей ---");
        Console.WriteLine($"{"Авто",-12} {"Пробег",8} {"Литры",8} {"Стоимость",10} {"Расход",8} {"Цена/км",8}");
        foreach (var plate in cars.Keys)
        {
            var stats = GetStats(plate);
            if (stats == null || stats.ContainsKey("error")) continue;
            Console.WriteLine($"{plate,-12} {stats["total_mileage"],8:F0} {stats["total_liters"],8:F1} {stats["total_cost"],10:F2} {stats["avg_consumption"],8:F2} {stats["cost_per_km"],8:F2}");
        }
    }

    public void ExportCSV(string filename)
    {
        using (var sw = new StreamWriter(filename))
        {
            sw.WriteLine("Plate,Name,Model,Date,Mileage,Liters,Price,Total");
            foreach (var kv in cars)
            {
                string plate = kv.Key;
                Car car = kv.Value;
                foreach (var r in car.Refuels)
                {
                    sw.WriteLine($"{plate},{car.Name},{car.Model},{r.Date},{r.Mileage:F2},{r.Liters:F2},{r.Price:F2},{r.Total:F2}");
                }
            }
        }
        Console.WriteLine($"Отчёт экспортирован в {filename}");
    }

    public void Save()
    {
        string json = JsonConvert.SerializeObject(cars, Formatting.Indented);
        File.WriteAllText(DataFile, json);
        Console.WriteLine("Данные сохранены.");
    }

    public void Load()
    {
        if (!File.Exists(DataFile)) return;
        try
        {
            string json = File.ReadAllText(DataFile);
            cars = JsonConvert.DeserializeObject<Dictionary<string, Car>>(json) ?? new Dictionary<string, Car>();
            Console.WriteLine("Данные загружены.");
        }
        catch (Exception e)
        {
            Console.WriteLine($"Ошибка загрузки: {e.Message}");
        }
    }

    static string ReadLine(string prompt)
    {
        Console.Write(prompt);
        return Console.ReadLine().Trim();
    }

    static double ReadDouble(string prompt)
    {
        while (true)
        {
            Console.Write(prompt);
            if (double.TryParse(Console.ReadLine(), out double val))
                return val;
            Console.WriteLine("Введите корректное число.");
        }
    }

    static void Main()
    {
        FuelStats app = new FuelStats();
        while (true)
        {
            Console.WriteLine("\n=== Учет топлива (статистика расхода) ===");
            Console.WriteLine("1. Добавить автомобиль");
            Console.WriteLine("2. Добавить заправку");
            Console.WriteLine("3. Список автомобилей");
            Console.WriteLine("4. Статистика по автомобилю");
            Console.WriteLine("5. Сравнение автомобилей");
            Console.WriteLine("6. Экспорт отчёта (CSV)");
            Console.WriteLine("7. Сохранить данные");
            Console.WriteLine("8. Загрузить данные");
            Console.WriteLine("9. Выход");
            string choice = ReadLine("Выберите действие: ");

            switch (choice)
            {
                case "1":
                    string plate = ReadLine("Госномер: ");
                    string name = ReadLine("Марка: ");
                    string model = ReadLine("Модель: ");
                    app.AddCar(plate, name, model);
                    break;
                case "2":
                    plate = ReadLine("Госномер: ");
                    string date = ReadLine("Дата (ГГГГ-ММ-ДД): ");
                    double mileage = ReadDouble("Пробег (км): ");
                    double liters = ReadDouble("Количество литров: ");
                    double price = ReadDouble("Цена за литр: ");
                    app.AddRefuel(plate, date, mileage, liters, price);
                    break;
                case "3":
                    app.ShowCars();
                    break;
                case "4":
                    plate = ReadLine("Госномер: ");
                    app.ShowStats(plate);
                    break;
                case "5":
                    app.CompareCars();
                    break;
                case "6":
                    app.ExportCSV("report.csv");
                    break;
                case "7":
                    app.Save();
                    break;
                case "8":
                    app.Load();
                    break;
                case "9":
                    Console.WriteLine("До свидания!");
                    return;
                default:
                    Console.WriteLine("Неверный выбор.");
                    break;
            }
        }
    }
}
