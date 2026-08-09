// fuel_stats.rs
use serde::{Deserialize, Serialize};
use std::collections::HashMap;
use std::fs;
use std::io::{self, Write};

#[derive(Serialize, Deserialize, Debug, Clone)]
struct Refuel {
    date: String,
    mileage: f64,
    liters: f64,
    price: f64,
    total: f64,
}

#[derive(Serialize, Deserialize, Debug, Clone)]
struct Car {
    name: String,
    model: String,
    refuels: Vec<Refuel>,
}

type CarMap = HashMap<String, Car>;

struct FuelStats {
    cars: CarMap,
}

impl FuelStats {
    fn new() -> Self {
        let mut fs = FuelStats { cars: HashMap::new() };
        fs.load();
        fs
    }

    fn add_car(&mut self, plate: &str, name: &str, model: &str) {
        if self.cars.contains_key(plate) {
            println!("Автомобиль с таким номером уже существует.");
            return;
        }
        let car = Car { name: name.to_string(), model: model.to_string(), refuels: Vec::new() };
        self.cars.insert(plate.to_string(), car);
        println!("Автомобиль {} ({}) добавлен.", name, plate);
    }

    fn add_refuel(&mut self, plate: &str, date: &str, mileage: f64, liters: f64, price: f64) {
        if let Some(car) = self.cars.get_mut(plate) {
            let total = liters * price;
            let refuel = Refuel { date: date.to_string(), mileage, liters, price, total };
            car.refuels.push(refuel);
            println!("Заправка добавлена для {}, стоимость {:.2}", plate, total);
        } else {
            println!("Автомобиль не найден.");
        }
    }

    fn get_stats(&self, plate: &str) -> Option<HashMap<String, f64>> {
        let car = self.cars.get(plate)?;
        if car.refuels.is_empty() { return None; }
        let mut total_liters = 0.0;
        let mut total_cost = 0.0;
        for r in &car.refuels {
            total_liters += r.liters;
            total_cost += r.total;
        }
        let first = &car.refuels[0];
        let last = car.refuels.last().unwrap();
        let total_mileage = last.mileage - first.mileage;
        let avg_consumption = if total_mileage > 0.0 { total_liters / total_mileage * 100.0 } else { 0.0 };
        let cost_per_km = if total_mileage > 0.0 { total_cost / total_mileage } else { 0.0 };
        let mut stats = HashMap::new();
        stats.insert("total_liters".to_string(), total_liters);
        stats.insert("total_cost".to_string(), total_cost);
        stats.insert("total_mileage".to_string(), total_mileage);
        stats.insert("avg_consumption".to_string(), avg_consumption);
        stats.insert("cost_per_km".to_string(), cost_per_km);
        Some(stats)
    }

    fn show_cars(&self) {
        if self.cars.is_empty() {
            println!("Нет автомобилей.");
            return;
        }
        println!("\n--- Список автомобилей ---");
        for (plate, car) in &self.cars {
            let total_liters: f64 = car.refuels.iter().map(|r| r.liters).sum();
            let total_cost: f64 = car.refuels.iter().map(|r| r.total).sum();
            let last_mileage = car.refuels.last().map_or(0.0, |r| r.mileage);
            println!("{}: {} {}, заправок: {}, литров: {:.1}, стоимость: {:.2}, пробег: {:.0}",
                plate, car.name, car.model, car.refuels.len(), total_liters, total_cost, last_mileage);
        }
    }

    fn show_stats(&self, plate: &str) {
        if let Some(stats) = self.get_stats(plate) {
            println!("\n--- Статистика для {} ---", plate);
            println!("Общий пробег: {:.2} км", stats["total_mileage"]);
            println!("Всего литров: {:.2}", stats["total_liters"]);
            println!("Общая стоимость: {:.2}", stats["total_cost"]);
            println!("Средний расход: {:.2} л/100км", stats["avg_consumption"]);
            println!("Стоимость 1 км: {:.2}", stats["cost_per_km"]);
        } else {
            println!("Автомобиль не найден или нет заправок.");
        }
    }

    fn compare_cars(&self) {
        if self.cars.is_empty() {
            println!("Нет автомобилей.");
            return;
        }
        println!("\n--- Сравнение автомобилей ---");
        println!("{:<12} {:>8} {:>8} {:>10} {:>8} {:>8}", "Авто", "Пробег", "Литры", "Стоимость", "Расход", "Цена/км");
        for (plate, _) in &self.cars {
            if let Some(stats) = self.get_stats(plate) {
                println!("{:<12} {:>8.0} {:>8.1} {:>10.2} {:>8.2} {:>8.2}",
                    plate,
                    stats["total_mileage"],
                    stats["total_liters"],
                    stats["total_cost"],
                    stats["avg_consumption"],
                    stats["cost_per_km"]);
            }
        }
    }

    fn export_csv(&self, filename: &str) {
        use std::io::Write;
        let mut file = fs::File::create(filename).unwrap();
        writeln!(file, "Plate,Name,Model,Date,Mileage,Liters,Price,Total").unwrap();
        for (plate, car) in &self.cars {
            for r in &car.refuels {
                writeln!(file, "{},{},{},{},{:.2},{:.2},{:.2},{:.2}",
                    plate, car.name, car.model, r.date, r.mileage, r.liters, r.price, r.total).unwrap();
            }
        }
        println!("Отчёт экспортирован в {}", filename);
    }

    fn save(&self) {
        let data = serde_json::to_string_pretty(&self.cars).unwrap();
        fs::write("fuel_data.json", data).unwrap();
        println!("Данные сохранены.");
    }

    fn load(&mut self) {
        if let Ok(data) = fs::read_to_string("fuel_data.json") {
            if let Ok(cars) = serde_json::from_str(&data) {
                self.cars = cars;
                println!("Данные загружены.");
            }
        }
    }
}

fn read_line(prompt: &str) -> String {
    print!("{}", prompt);
    io::stdout().flush().unwrap();
    let mut input = String::new();
    io::stdin().read_line(&mut input).unwrap();
    input.trim().to_string()
}

fn read_float(prompt: &str) -> f64 {
    loop {
        let input = read_line(prompt);
        if let Ok(val) = input.parse() {
            return val;
        }
        println!("Введите корректное число.");
    }
}

fn main() {
    let mut app = FuelStats::new();
    loop {
        println!("\n=== Учет топлива (статистика расхода) ===");
        println!("1. Добавить автомобиль");
        println!("2. Добавить заправку");
        println!("3. Список автомобилей");
        println!("4. Статистика по автомобилю");
        println!("5. Сравнение автомобилей");
        println!("6. Экспорт отчёта (CSV)");
        println!("7. Сохранить данные");
        println!("8. Загрузить данные");
        println!("9. Выход");
        let choice = read_line("Выберите действие: ");

        match choice.as_str() {
            "1" => {
                let plate = read_line("Госномер: ");
                let name = read_line("Марка: ");
                let model = read_line("Модель: ");
                app.add_car(&plate, &name, &model);
            }
            "2" => {
                let plate = read_line("Госномер: ");
                let date = read_line("Дата (ГГГГ-ММ-ДД): ");
                let mileage = read_float("Пробег (км): ");
                let liters = read_float("Количество литров: ");
                let price = read_float("Цена за литр: ");
                app.add_refuel(&plate, &date, mileage, liters, price);
            }
            "3" => app.show_cars(),
            "4" => {
                let plate = read_line("Госномер: ");
                app.show_stats(&plate);
            }
            "5" => app.compare_cars(),
            "6" => app.export_csv("report.csv"),
            "7" => app.save(),
            "8" => app.load(),
            "9" => {
                println!("До свидания!");
                break;
            }
            _ => println!("Неверный выбор."),
        }
    }
}
