// fuel_stats.cpp
#include <iostream>
#include <fstream>
#include <string>
#include <vector>
#include <map>
#include <iomanip>
#include <nlohmann/json.hpp>

using json = nlohmann::json;
using namespace std;

struct Refuel {
    string date;
    double mileage;
    double liters;
    double price;
    double total;
};

struct Car {
    string name;
    string model;
    vector<Refuel> refuels;
};

class FuelStats {
private:
    map<string, Car> cars;
    const string DATA_FILE = "fuel_data.json";

public:
    FuelStats() { load(); }

    void addCar(const string& plate, const string& name, const string& model) {
        if (cars.find(plate) != cars.end()) {
            cout << "Автомобиль с таким номером уже существует." << endl;
            return;
        }
        Car car{name, model, {}};
        cars[plate] = car;
        cout << "Автомобиль " << name << " (" << plate << ") добавлен." << endl;
    }

    void addRefuel(const string& plate, const string& date, double mileage, double liters, double price) {
        auto it = cars.find(plate);
        if (it == cars.end()) {
            cout << "Автомобиль не найден." << endl;
            return;
        }
        double total = liters * price;
        Refuel ref{date, mileage, liters, price, total};
        it->second.refuels.push_back(ref);
        cout << "Заправка добавлена для " << plate << ", стоимость " << fixed << setprecision(2) << total << endl;
    }

    void showCars() {
        if (cars.empty()) {
            cout << "Нет автомобилей." << endl;
            return;
        }
        cout << "\n--- Список автомобилей ---" << endl;
        for (const auto& [plate, car] : cars) {
            double totalLiters = 0, totalCost = 0;
            double lastMileage = 0;
            for (const auto& r : car.refuels) {
                totalLiters += r.liters;
                totalCost += r.total;
                lastMileage = r.mileage;
            }
            cout << plate << ": " << car.name << " " << car.model
                 << ", заправок: " << car.refuels.size()
                 << ", литров: " << fixed << setprecision(1) << totalLiters
                 << ", стоимость: " << fixed << setprecision(2) << totalCost
                 << ", пробег: " << fixed << setprecision(0) << lastMileage << endl;
        }
    }

    void showStats(const string& plate) {
        auto it = cars.find(plate);
        if (it == cars.end()) {
            cout << "Автомобиль не найден." << endl;
            return;
        }
        const auto& refuels = it->second.refuels;
        if (refuels.empty()) {
            cout << "Нет заправок." << endl;
            return;
        }
        double totalLiters = 0, totalCost = 0;
        for (const auto& r : refuels) {
            totalLiters += r.liters;
            totalCost += r.total;
        }
        double totalMileage = refuels.back().mileage - refuels.front().mileage;
        double avgConsumption = 0, costPerKm = 0;
        if (totalMileage > 0) {
            avgConsumption = totalLiters / totalMileage * 100;
            costPerKm = totalCost / totalMileage;
        }
        cout << "\n--- Статистика для " << plate << " ---" << endl;
        cout << "Общий пробег: " << fixed << setprecision(2) << totalMileage << " км" << endl;
        cout << "Всего литров: " << fixed << setprecision(2) << totalLiters << endl;
        cout << "Общая стоимость: " << fixed << setprecision(2) << totalCost << endl;
        cout << "Средний расход: " << fixed << setprecision(2) << avgConsumption << " л/100км" << endl;
        cout << "Стоимость 1 км: " << fixed << setprecision(2) << costPerKm << endl;
    }

    void compareCars() {
        if (cars.empty()) {
            cout << "Нет автомобилей." << endl;
            return;
        }
        cout << "\n--- Сравнение автомобилей ---" << endl;
        cout << left << setw(12) << "Авто"
             << right << setw(8) << "Пробег"
             << setw(8) << "Литры"
             << setw(10) << "Стоимость"
             << setw(8) << "Расход"
             << setw(8) << "Цена/км" << endl;
        for (const auto& [plate, car] : cars) {
            if (car.refuels.empty()) continue;
            double totalLiters = 0, totalCost = 0;
            for (const auto& r : car.refuels) {
                totalLiters += r.liters;
                totalCost += r.total;
            }
            double totalMileage = car.refuels.back().mileage - car.refuels.front().mileage;
            double avgConsumption = 0, costPerKm = 0;
            if (totalMileage > 0) {
                avgConsumption = totalLiters / totalMileage * 100;
                costPerKm = totalCost / totalMileage;
            }
            cout << left << setw(12) << plate
                 << right << setw(8) << (int)totalMileage
                 << setw(8) << fixed << setprecision(1) << totalLiters
                 << setw(10) << fixed << setprecision(2) << totalCost
                 << setw(8) << fixed << setprecision(2) << avgConsumption
                 << setw(8) << fixed << setprecision(2) << costPerKm << endl;
        }
    }

    void exportCSV(const string& filename) {
        ofstream file(filename);
        if (!file.is_open()) {
            cout << "Ошибка создания файла." << endl;
            return;
        }
        file << "Plate,Name,Model,Date,Mileage,Liters,Price,Total\n";
        for (const auto& [plate, car] : cars) {
            for (const auto& r : car.refuels) {
                file << plate << "," << car.name << "," << car.model << ","
                     << r.date << "," << r.mileage << "," << r.liters << ","
                     << r.price << "," << r.total << "\n";
            }
        }
        file.close();
        cout << "Отчёт экспортирован в " << filename << endl;
    }

    void save() {
        json j;
        for (const auto& [plate, car] : cars) {
            json refuelsJson = json::array();
            for (const auto& r : car.refuels) {
                refuelsJson.push_back({
                    {"date", r.date},
                    {"mileage", r.mileage},
                    {"liters", r.liters},
                    {"price", r.price},
                    {"total", r.total}
                });
            }
            j[plate] = {
                {"name", car.name},
                {"model", car.model},
                {"refuels", refuelsJson}
            };
        }
        ofstream file(DATA_FILE);
        if (file.is_open()) {
            file << j.dump(4);
            cout << "Данные сохранены." << endl;
        } else {
            cout << "Ошибка сохранения." << endl;
        }
    }

    void load() {
        ifstream file(DATA_FILE);
        if (!file.is_open()) return;
        json j;
        file >> j;
        for (auto& [plate, carJson] : j.items()) {
            Car car;
            car.name = carJson["name"];
            car.model = carJson["model"];
            for (const auto& rJson : carJson["refuels"]) {
                Refuel r;
                r.date = rJson["date"];
                r.mileage = rJson["mileage"];
                r.liters = rJson["liters"];
                r.price = rJson["price"];
                r.total = rJson["total"];
                car.refuels.push_back(r);
            }
            cars[plate] = car;
        }
        cout << "Данные загружены." << endl;
    }
};

string readLine(const string& prompt) {
    cout << prompt;
    string input;
    getline(cin, input);
    return input;
}

double readDouble(const string& prompt) {
    while (true) {
        string input = readLine(prompt);
        try {
            return stod(input);
        } catch (...) {
            cout << "Введите корректное число." << endl;
        }
    }
}

int main() {
    FuelStats app;
    while (true) {
        cout << "\n=== Учет топлива (статистика расхода) ===" << endl;
        cout << "1. Добавить автомобиль" << endl;
        cout << "2. Добавить заправку" << endl;
        cout << "3. Список автомобилей" << endl;
        cout << "4. Статистика по автомобилю" << endl;
        cout << "5. Сравнение автомобилей" << endl;
        cout << "6. Экспорт отчёта (CSV)" << endl;
        cout << "7. Сохранить данные" << endl;
        cout << "8. Загрузить данные" << endl;
        cout << "9. Выход" << endl;
        string choice = readLine("Выберите действие: ");

        if (choice == "1") {
            string plate = readLine("Госномер: ");
            string name = readLine("Марка: ");
            string model = readLine("Модель: ");
            app.addCar(plate, name, model);
        } else if (choice == "2") {
            string plate = readLine("Госномер: ");
            string date = readLine("Дата (ГГГГ-ММ-ДД): ");
            double mileage = readDouble("Пробег (км): ");
            double liters = readDouble("Количество литров: ");
            double price = readDouble("Цена за литр: ");
            app.addRefuel(plate, date, mileage, liters, price);
        } else if (choice == "3") {
            app.showCars();
        } else if (choice == "4") {
            string plate = readLine("Госномер: ");
            app.showStats(plate);
        } else if (choice == "5") {
            app.compareCars();
        } else if (choice == "6") {
            app.exportCSV("report.csv");
        } else if (choice == "7") {
            app.save();
        } else if (choice == "8") {
            app.load();
        } else if (choice == "9") {
            cout << "До свидания!" << endl;
            break;
        } else {
            cout << "Неверный выбор." << endl;
        }
    }
    return 0;
}
