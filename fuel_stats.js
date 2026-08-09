// fuel_stats.js
const fs = require('fs');
const readline = require('readline');

const rl = readline.createInterface({
    input: process.stdin,
    output: process.stdout
});

const DATA_FILE = 'fuel_data.json';

class FuelStats {
    constructor() {
        this.cars = {};
        this.load();
    }

    addCar(plate, name, model) {
        if (this.cars[plate]) {
            console.log('Автомобиль с таким номером уже существует.');
            return;
        }
        this.cars[plate] = { name, model, refuels: [] };
        console.log(`Автомобиль ${name} (${plate}) добавлен.`);
    }

    addRefuel(plate, date, mileage, liters, price) {
        const car = this.cars[plate];
        if (!car) {
            console.log('Автомобиль не найден.');
            return;
        }
        const total = liters * price;
        car.refuels.push({ date, mileage, liters, price, total });
        console.log(`Заправка добавлена для ${plate}, стоимость ${total.toFixed(2)}`);
    }

    getStats(plate) {
        const car = this.cars[plate];
        if (!car) return null;
        const refuels = car.refuels;
        if (refuels.length === 0) return { error: 'Нет заправок' };
        const totalLiters = refuels.reduce((s, r) => s + r.liters, 0);
        const totalCost = refuels.reduce((s, r) => s + r.total, 0);
        const totalMileage = refuels[refuels.length-1].mileage - refuels[0].mileage;
        const avgConsumption = totalMileage > 0 ? (totalLiters / totalMileage * 100) : 0;
        const costPerKm = totalMileage > 0 ? (totalCost / totalMileage) : 0;
        return { totalLiters, totalCost, totalMileage, avgConsumption, costPerKm };
    }

    showCars() {
        const plates = Object.keys(this.cars);
        if (plates.length === 0) {
            console.log('Нет автомобилей.');
            return;
        }
        console.log('\n--- Список автомобилей ---');
        for (const plate of plates) {
            const car = this.cars[plate];
            const refuels = car.refuels;
            const totalLiters = refuels.reduce((s, r) => s + r.liters, 0);
            const totalCost = refuels.reduce((s, r) => s + r.total, 0);
            const lastMileage = refuels.length ? refuels[refuels.length-1].mileage : 0;
            console.log(`${plate}: ${car.name} ${car.model}, заправок: ${refuels.length}, литров: ${totalLiters.toFixed(1)}, стоимость: ${totalCost.toFixed(2)}, пробег: ${lastMileage.toFixed(0)}`);
        }
    }

    showStats(plate) {
        const stats = this.getStats(plate);
        if (!stats) {
            console.log('Автомобиль не найден.');
            return;
        }
        if (stats.error) {
            console.log(stats.error);
            return;
        }
        console.log(`\n--- Статистика для ${plate} ---`);
        console.log(`Общий пробег: ${stats.totalMileage.toFixed(2)} км`);
        console.log(`Всего литров: ${stats.totalLiters.toFixed(2)}`);
        console.log(`Общая стоимость: ${stats.totalCost.toFixed(2)}`);
        console.log(`Средний расход: ${stats.avgConsumption.toFixed(2)} л/100км`);
        console.log(`Стоимость 1 км: ${stats.costPerKm.toFixed(2)}`);
    }

    compareCars() {
        const plates = Object.keys(this.cars);
        if (plates.length === 0) {
            console.log('Нет автомобилей.');
            return;
        }
        console.log('\n--- Сравнение автомобилей ---');
        console.log(`${'Авто'.padEnd(12)} ${'Пробег'.padStart(8)} ${'Литры'.padStart(8)} ${'Стоимость'.padStart(10)} ${'Расход'.padStart(8)} ${'Цена/км'.padStart(8)}`);
        for (const plate of plates) {
            const stats = this.getStats(plate);
            if (!stats || stats.error) continue;
            console.log(`${plate.padEnd(12)} ${String(Math.round(stats.totalMileage)).padStart(8)} ${stats.totalLiters.toFixed(1).padStart(8)} ${stats.totalCost.toFixed(2).padStart(10)} ${stats.avgConsumption.toFixed(2).padStart(8)} ${stats.costPerKm.toFixed(2).padStart(8)}`);
        }
    }

    exportCSV(filename) {
        let lines = ['Plate,Name,Model,Date,Mileage,Liters,Price,Total'];
        for (const [plate, car] of Object.entries(this.cars)) {
            for (const r of car.refuels) {
                lines.push(`${plate},${car.name},${car.model},${r.date},${r.mileage.toFixed(2)},${r.liters.toFixed(2)},${r.price.toFixed(2)},${r.total.toFixed(2)}`);
            }
        }
        fs.writeFileSync(filename, lines.join('\n'));
        console.log(`Отчёт экспортирован в ${filename}`);
    }

    save() {
        fs.writeFileSync(DATA_FILE, JSON.stringify(this.cars, null, 2));
        console.log('Данные сохранены.');
    }

    load() {
        if (!fs.existsSync(DATA_FILE)) return;
        try {
            const data = fs.readFileSync(DATA_FILE);
            this.cars = JSON.parse(data);
            console.log('Данные загружены.');
        } catch (e) {
            console.log('Ошибка загрузки:', e.message);
        }
    }
}

function question(prompt) {
    return new Promise((resolve) => {
        rl.question(prompt, resolve);
    });
}

async function main() {
    const app = new FuelStats();
    while (true) {
        console.log('\n=== Учет топлива (статистика расхода) ===');
        console.log('1. Добавить автомобиль');
        console.log('2. Добавить заправку');
        console.log('3. Список автомобилей');
        console.log('4. Статистика по автомобилю');
        console.log('5. Сравнение автомобилей');
        console.log('6. Экспорт отчёта (CSV)');
        console.log('7. Сохранить данные');
        console.log('8. Загрузить данные');
        console.log('9. Выход');
        const choice = await question('Выберите действие: ');

        switch (choice.trim()) {
            case '1': {
                const plate = await question('Госномер: ');
                const name = await question('Марка: ');
                const model = await question('Модель: ');
                app.addCar(plate, name, model);
                break;
            }
            case '2': {
                const plate = await question('Госномер: ');
                const date = await question('Дата (ГГГГ-ММ-ДД): ');
                const mileage = parseFloat(await question('Пробег (км): '));
                const liters = parseFloat(await question('Количество литров: '));
                const price = parseFloat(await question('Цена за литр: '));
                app.addRefuel(plate, date, mileage, liters, price);
                break;
            }
            case '3':
                app.showCars();
                break;
            case '4': {
                const plate = await question('Госномер: ');
                app.showStats(plate);
                break;
            }
            case '5':
                app.compareCars();
                break;
            case '6':
                app.exportCSV('report.csv');
                break;
            case '7':
                app.save();
                break;
            case '8':
                app.load();
                break;
            case '9':
                console.log('До свидания!');
                rl.close();
                return;
            default:
                console.log('Неверный выбор.');
        }
    }
}

main().catch(console.error);
