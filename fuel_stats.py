# fuel_stats.py
import json
import os
from datetime import datetime
from collections import defaultdict
from statistics import linear_regression

DATA_FILE = "fuel_data.json"

class Car:
    def __init__(self, plate, name, model):
        self.plate = plate
        self.name = name
        self.model = model
        self.refuels = []  # list of dict: {date, mileage, liters, price, total}

class FuelStats:
    def __init__(self):
        self.cars = {}  # plate -> Car
        self.load()

    def add_car(self, plate, name, model):
        if plate in self.cars:
            print("Автомобиль с таким номером уже существует.")
            return
        self.cars[plate] = Car(plate, name, model)
        print(f"Автомобиль {name} ({plate}) добавлен.")

    def add_refuel(self, plate, date, mileage, liters, price):
        if plate not in self.cars:
            print("Автомобиль не найден.")
            return
        total = liters * price
        refuel = {"date": date, "mileage": mileage, "liters": liters, "price": price, "total": total}
        self.cars[plate].refuels.append(refuel)
        print(f"Заправка добавлена для {plate}, стоимость {total:.2f}")

    def get_stats(self, plate):
        car = self.cars.get(plate)
        if not car:
            return None
        refuels = car.refuels
        if not refuels:
            return {"error": "Нет заправок"}
        # Общие показатели
        total_liters = sum(r["liters"] for r in refuels)
        total_cost = sum(r["total"] for r in refuels)
        first_mileage = refuels[0]["mileage"]
        last_mileage = refuels[-1]["mileage"]
        total_mileage = last_mileage - first_mileage
        avg_consumption = (total_liters / total_mileage * 100) if total_mileage > 0 else 0
        cost_per_km = total_cost / total_mileage if total_mileage > 0 else 0

        # Месячная статистика
        monthly = defaultdict(lambda: {"liters": 0, "mileage": 0, "cost": 0})
        for i in range(1, len(refuels)):
            r = refuels[i]
            prev = refuels[i-1]
            month_key = r["date"][:7]  # YYYY-MM
            monthly[month_key]["liters"] += r["liters"]
            monthly[month_key]["mileage"] += r["mileage"] - prev["mileage"]
            monthly[month_key]["cost"] += r["total"]
        month_stats = []
        for mon, data in sorted(monthly.items()):
            avg = (data["liters"] / data["mileage"] * 100) if data["mileage"] > 0 else 0
            month_stats.append({
                "month": mon,
                "consumption": round(avg, 2),
                "cost": round(data["cost"], 2),
                "mileage": data["mileage"]
            })

        # Прогноз (линейная регрессия по месяцам)
        forecast = None
        if len(month_stats) >= 3:
            x = list(range(len(month_stats)))
            y = [m["consumption"] for m in month_stats]
            try:
                slope, intercept = linear_regression(x, y)
                next_x = len(month_stats)
                forecast = round(slope * next_x + intercept, 2)
            except:
                forecast = None

        return {
            "total_liters": round(total_liters, 2),
            "total_cost": round(total_cost, 2),
            "total_mileage": round(total_mileage, 2),
            "avg_consumption": round(avg_consumption, 2),
            "cost_per_km": round(cost_per_km, 2),
            "monthly": month_stats,
            "forecast": forecast
        }

    def show_cars(self):
        if not self.cars:
            print("Нет автомобилей.")
            return
        print("\n--- Список автомобилей ---")
        for plate, car in self.cars.items():
            refuels = car.refuels
            total_liters = sum(r["liters"] for r in refuels)
            total_cost = sum(r["total"] for r in refuels)
            last_mileage = refuels[-1]["mileage"] if refuels else 0
            print(f"{plate}: {car.name} {car.model}, заправок: {len(refuels)}, "
                  f"литров: {total_liters:.1f}, стоимость: {total_cost:.2f}, пробег: {last_mileage}")

    def show_stats(self, plate):
        stats = self.get_stats(plate)
        if stats is None:
            print("Автомобиль не найден.")
            return
        if "error" in stats:
            print(stats["error"])
            return
        print(f"\n--- Статистика для {plate} ---")
        print(f"Общий пробег: {stats['total_mileage']:.2f} км")
        print(f"Всего литров: {stats['total_liters']:.2f}")
        print(f"Общая стоимость: {stats['total_cost']:.2f}")
        print(f"Средний расход: {stats['avg_consumption']:.2f} л/100км")
        print(f"Стоимость 1 км: {stats['cost_per_km']:.2f}")
        if stats["monthly"]:
            print("\nРасход по месяцам:")
            print("Месяц    л/100км  Стоимость  Пробег")
            for m in stats["monthly"]:
                print(f"{m['month']}  {m['consumption']:>6.2f}   {m['cost']:>8.2f}  {m['mileage']:>6.0f}")
        if stats["forecast"] is not None:
            print(f"Прогноз расхода на следующий месяц: {stats['forecast']:.2f} л/100км")

    def compare_cars(self):
        if not self.cars:
            print("Нет автомобилей.")
            return
        print("\n--- Сравнение автомобилей ---")
        headers = ["Авто", "Пробег", "Литры", "Стоимость", "Расход", "Цена/км"]
        print(f"{headers[0]:<12} {headers[1]:>8} {headers[2]:>8} {headers[3]:>10} {headers[4]:>8} {headers[5]:>8}")
        for plate, car in self.cars.items():
            stats = self.get_stats(plate)
            if stats is None or "error" in stats:
                continue
            print(f"{plate:<12} {stats['total_mileage']:>8.0f} {stats['total_liters']:>8.1f} "
                  f"{stats['total_cost']:>10.2f} {stats['avg_consumption']:>8.2f} {stats['cost_per_km']:>8.2f}")

    def export_csv(self, filename="report.csv"):
        import csv
        with open(filename, 'w', newline='') as f:
            writer = csv.writer(f)
            writer.writerow(["Plate", "Name", "Model", "Date", "Mileage", "Liters", "Price", "Total"])
            for plate, car in self.cars.items():
                for r in car.refuels:
                    writer.writerow([plate, car.name, car.model, r["date"], r["mileage"], r["liters"], r["price"], r["total"]])
        print(f"Отчёт экспортирован в {filename}")

    def save(self):
        data = {}
        for plate, car in self.cars.items():
            data[plate] = {
                "name": car.name,
                "model": car.model,
                "refuels": car.refuels
            }
        with open(DATA_FILE, 'w') as f:
            json.dump(data, f, indent=2)
        print("Данные сохранены.")

    def load(self):
        if not os.path.exists(DATA_FILE):
            return
        try:
            with open(DATA_FILE, 'r') as f:
                data = json.load(f)
            for plate, info in data.items():
                car = Car(plate, info["name"], info["model"])
                car.refuels = info["refuels"]
                self.cars[plate] = car
            print("Данные загружены.")
        except Exception as e:
            print(f"Ошибка загрузки: {e}")

def main():
    app = FuelStats()
    while True:
        print("\n=== Учет топлива (статистика расхода) ===")
        print("1. Добавить автомобиль")
        print("2. Добавить заправку")
        print("3. Список автомобилей")
        print("4. Статистика по автомобилю")
        print("5. Сравнение автомобилей")
        print("6. Экспорт отчёта (CSV)")
        print("7. Сохранить данные")
        print("8. Загрузить данные")
        print("9. Выход")
        choice = input("Выберите действие: ").strip()

        if choice == '1':
            plate = input("Госномер: ").strip()
            name = input("Марка: ").strip()
            model = input("Модель: ").strip()
            app.add_car(plate, name, model)
        elif choice == '2':
            plate = input("Госномер: ").strip()
            date = input("Дата (ГГГГ-ММ-ДД): ").strip()
            mileage = float(input("Пробег (км): ").strip())
            liters = float(input("Количество литров: ").strip())
            price = float(input("Цена за литр: ").strip())
            app.add_refuel(plate, date, mileage, liters, price)
        elif choice == '3':
            app.show_cars()
        elif choice == '4':
            plate = input("Госномер: ").strip()
            app.show_stats(plate)
        elif choice == '5':
            app.compare_cars()
        elif choice == '6':
            app.export_csv()
        elif choice == '7':
            app.save()
        elif choice == '8':
            app.load()
        elif choice == '9':
            print("До свидания!")
            break
        else:
            print("Неверный выбор.")

if __name__ == "__main__":
    main()
