// FuelStats.java
import com.google.gson.Gson;
import com.google.gson.GsonBuilder;
import com.google.gson.reflect.TypeToken;

import java.io.*;
import java.lang.reflect.Type;
import java.util.*;

public class FuelStats {
    private static final String DATA_FILE = "fuel_data.json";
    private Map<String, Car> cars = new HashMap<>();
    private Gson gson = new GsonBuilder().setPrettyPrinting().create();

    static class Refuel {
        String date;
        double mileage;
        double liters;
        double price;
        double total;
    }

    static class Car {
        String name;
        String model;
        List<Refuel> refuels = new ArrayList<>();
    }

    public FuelStats() {
        load();
    }

    public void addCar(String plate, String name, String model) {
        if (cars.containsKey(plate)) {
            System.out.println("Автомобиль с таким номером уже существует.");
            return;
        }
        Car car = new Car();
        car.name = name;
        car.model = model;
        cars.put(plate, car);
        System.out.printf("Автомобиль %s (%s) добавлен.\n", name, plate);
    }

    public void addRefuel(String plate, String date, double mileage, double liters, double price) {
        Car car = cars.get(plate);
        if (car == null) {
            System.out.println("Автомобиль не найден.");
            return;
        }
        Refuel refuel = new Refuel();
        refuel.date = date;
        refuel.mileage = mileage;
        refuel.liters = liters;
        refuel.price = price;
        refuel.total = liters * price;
        car.refuels.add(refuel);
        System.out.printf("Заправка добавлена для %s, стоимость %.2f\n", plate, refuel.total);
    }

    private Map<String, Object> getStats(String plate) {
        Car car = cars.get(plate);
        if (car == null) return null;
        List<Refuel> refuels = car.refuels;
        if (refuels.isEmpty()) return Collections.singletonMap("error", "Нет заправок");
        double totalLiters = 0, totalCost = 0;
        for (Refuel r : refuels) {
            totalLiters += r.liters;
            totalCost += r.total;
        }
        double totalMileage = refuels.get(refuels.size()-1).mileage - refuels.get(0).mileage;
        double avgConsumption = totalMileage > 0 ? totalLiters / totalMileage * 100 : 0;
        double costPerKm = totalMileage > 0 ? totalCost / totalMileage : 0;
        Map<String, Object> stats = new HashMap<>();
        stats.put("total_liters", totalLiters);
        stats.put("total_cost", totalCost);
        stats.put("total_mileage", totalMileage);
        stats.put("avg_consumption", avgConsumption);
        stats.put("cost_per_km", costPerKm);
        return stats;
    }

    public void showCars() {
        if (cars.isEmpty()) {
            System.out.println("Нет автомобилей.");
            return;
        }
        System.out.println("\n--- Список автомобилей ---");
        for (Map.Entry<String, Car> entry : cars.entrySet()) {
            String plate = entry.getKey();
            Car car = entry.getValue();
            double totalLiters = 0, totalCost = 0;
            double lastMileage = 0;
            for (Refuel r : car.refuels) {
                totalLiters += r.liters;
                totalCost += r.total;
                lastMileage = r.mileage;
            }
            System.out.printf("%s: %s %s, заправок: %d, литров: %.1f, стоимость: %.2f, пробег: %.0f\n",
                    plate, car.name, car.model, car.refuels.size(), totalLiters, totalCost, lastMileage);
        }
    }

    public void showStats(String plate) {
        Map<String, Object> stats = getStats(plate);
        if (stats == null) {
            System.out.println("Автомобиль не найден.");
            return;
        }
        if (stats.containsKey("error")) {
            System.out.println(stats.get("error"));
            return;
        }
        System.out.printf("\n--- Статистика для %s ---\n", plate);
        System.out.printf("Общий пробег: %.2f км\n", stats.get("total_mileage"));
        System.out.printf("Всего литров: %.2f\n", stats.get("total_liters"));
        System.out.printf("Общая стоимость: %.2f\n", stats.get("total_cost"));
        System.out.printf("Средний расход: %.2f л/100км\n", stats.get("avg_consumption"));
        System.out.printf("Стоимость 1 км: %.2f\n", stats.get("cost_per_km"));
    }

    public void compareCars() {
        if (cars.isEmpty()) {
            System.out.println("Нет автомобилей.");
            return;
        }
        System.out.println("\n--- Сравнение автомобилей ---");
        System.out.printf("%-12s %8s %8s %10s %8s %8s\n", "Авто", "Пробег", "Литры", "Стоимость", "Расход", "Цена/км");
        for (String plate : cars.keySet()) {
            Map<String, Object> stats = getStats(plate);
            if (stats == null || stats.containsKey("error")) continue;
            System.out.printf("%-12s %8.0f %8.1f %10.2f %8.2f %8.2f\n",
                    plate,
                    (double)stats.get("total_mileage"),
                    (double)stats.get("total_liters"),
                    (double)stats.get("total_cost"),
                    (double)stats.get("avg_consumption"),
                    (double)stats.get("cost_per_km"));
        }
    }

    public void exportCSV(String filename) {
        try (PrintWriter pw = new PrintWriter(filename)) {
            pw.println("Plate,Name,Model,Date,Mileage,Liters,Price,Total");
            for (Map.Entry<String, Car> entry : cars.entrySet()) {
                String plate = entry.getKey();
                Car car = entry.getValue();
                for (Refuel r : car.refuels) {
                    pw.printf("%s,%s,%s,%s,%.2f,%.2f,%.2f,%.2f\n",
                            plate, car.name, car.model, r.date, r.mileage, r.liters, r.price, r.total);
                }
            }
            System.out.println("Отчёт экспортирован в " + filename);
        } catch (IOException e) {
            System.out.println("Ошибка экспорта: " + e.getMessage());
        }
    }

    public void save() {
        try (Writer w = new FileWriter(DATA_FILE)) {
            gson.toJson(cars, w);
            System.out.println("Данные сохранены.");
        } catch (IOException e) {
            System.out.println("Ошибка сохранения: " + e.getMessage());
        }
    }

    public void load() {
        File file = new File(DATA_FILE);
        if (!file.exists()) return;
        try (Reader r = new FileReader(file)) {
            Type type = new TypeToken<Map<String, Car>>(){}.getType();
            cars = gson.fromJson(r, type);
            if (cars == null) cars = new HashMap<>();
            System.out.println("Данные загружены.");
        } catch (IOException e) {
            System.out.println("Ошибка загрузки: " + e.getMessage());
        }
    }

    private static String readLine(String prompt) throws IOException {
        System.out.print(prompt);
        BufferedReader br = new BufferedReader(new InputStreamReader(System.in));
        return br.readLine().trim();
    }

    private static double readDouble(String prompt) throws IOException {
        while (true) {
            try {
                return Double.parseDouble(readLine(prompt));
            } catch (NumberFormatException e) {
                System.out.println("Введите корректное число.");
            }
        }
    }

    public static void main(String[] args) throws IOException {
        FuelStats app = new FuelStats();
        while (true) {
            System.out.println("\n=== Учет топлива (статистика расхода) ===");
            System.out.println("1. Добавить автомобиль");
            System.out.println("2. Добавить заправку");
            System.out.println("3. Список автомобилей");
            System.out.println("4. Статистика по автомобилю");
            System.out.println("5. Сравнение автомобилей");
            System.out.println("6. Экспорт отчёта (CSV)");
            System.out.println("7. Сохранить данные");
            System.out.println("8. Загрузить данные");
            System.out.println("9. Выход");
            String choice = readLine("Выберите действие: ");

            switch (choice) {
                case "1":
                    String plate = readLine("Госномер: ");
                    String name = readLine("Марка: ");
                    String model = readLine("Модель: ");
                    app.addCar(plate, name, model);
                    break;
                case "2":
                    plate = readLine("Госномер: ");
                    String date = readLine("Дата (ГГГГ-ММ-ДД): ");
                    double mileage = readDouble("Пробег (км): ");
                    double liters = readDouble("Количество литров: ");
                    double price = readDouble("Цена за литр: ");
                    app.addRefuel(plate, date, mileage, liters, price);
                    break;
                case "3":
                    app.showCars();
                    break;
                case "4":
                    plate = readLine("Госномер: ");
                    app.showStats(plate);
                    break;
                case "5":
                    app.compareCars();
                    break;
                case "6":
                    app.exportCSV("report.csv");
                    break;
                case "7":
                    app.save();
                    break;
                case "8":
                    app.load();
                    break;
                case "9":
                    System.out.println("До свидания!");
                    return;
                default:
                    System.out.println("Неверный выбор.");
            }
        }
    }
}
