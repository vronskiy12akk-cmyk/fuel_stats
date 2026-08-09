# fuel_stats.rb
require 'json'
require 'date'

DATA_FILE = 'fuel_data.json'

class FuelStats
  def initialize
    @cars = {}  # plate -> { name, model, refuels: [{date, mileage, liters, price, total}] }
    load_data
  end

  def add_car(plate, name, model)
    if @cars.key?(plate)
      puts "Автомобиль с таким номером уже существует."
      return
    end
    @cars[plate] = { 'name' => name, 'model' => model, 'refuels' => [] }
    puts "Автомобиль #{name} (#{plate}) добавлен."
  end

  def add_refuel(plate, date, mileage, liters, price)
    car = @cars[plate]
    unless car
      puts "Автомобиль не найден."
      return
    end
    total = liters * price
    car['refuels'] << { 'date' => date, 'mileage' => mileage, 'liters' => liters, 'price' => price, 'total' => total }
    puts "Заправка добавлена для #{plate}, стоимость #{'%.2f' % total}"
  end

  def get_stats(plate)
    car = @cars[plate]
    return nil unless car
    refuels = car['refuels']
    return { 'error' => 'Нет заправок' } if refuels.empty?
    total_liters = refuels.sum { |r| r['liters'] }
    total_cost = refuels.sum { |r| r['total'] }
    total_mileage = refuels.last['mileage'] - refuels.first['mileage']
    avg_consumption = total_mileage > 0 ? total_liters / total_mileage * 100 : 0
    cost_per_km = total_mileage > 0 ? total_cost / total_mileage : 0
    {
      'total_liters' => total_liters,
      'total_cost' => total_cost,
      'total_mileage' => total_mileage,
      'avg_consumption' => avg_consumption,
      'cost_per_km' => cost_per_km
    }
  end

  def show_cars
    if @cars.empty?
      puts "Нет автомобилей."
      return
    end
    puts "\n--- Список автомобилей ---"
    @cars.each do |plate, car|
      refuels = car['refuels']
      total_liters = refuels.sum { |r| r['liters'] }
      total_cost = refuels.sum { |r| r['total'] }
      last_mileage = refuels.last ? refuels.last['mileage'] : 0
      puts "#{plate}: #{car['name']} #{car['model']}, заправок: #{refuels.size}, литров: #{'%.1f' % total_liters}, стоимость: #{'%.2f' % total_cost}, пробег: #{'%.0f' % last_mileage}"
    end
  end

  def show_stats(plate)
    stats = get_stats(plate)
    unless stats
      puts "Автомобиль не найден."
      return
    end
    if stats['error']
      puts stats['error']
      return
    end
    puts "\n--- Статистика для #{plate} ---"
    puts "Общий пробег: #{'%.2f' % stats['total_mileage']} км"
    puts "Всего литров: #{'%.2f' % stats['total_liters']}"
    puts "Общая стоимость: #{'%.2f' % stats['total_cost']}"
    puts "Средний расход: #{'%.2f' % stats['avg_consumption']} л/100км"
    puts "Стоимость 1 км: #{'%.2f' % stats['cost_per_km']}"
  end

  def compare_cars
    if @cars.empty?
      puts "Нет автомобилей."
      return
    end
    puts "\n--- Сравнение автомобилей ---"
    printf("%-12s %8s %8s %10s %8s %8s\n", "Авто", "Пробег", "Литры", "Стоимость", "Расход", "Цена/км")
    @cars.keys.each do |plate|
      stats = get_stats(plate)
      next unless stats && !stats['error']
      printf("%-12s %8.0f %8.1f %10.2f %8.2f %8.2f\n",
        plate,
        stats['total_mileage'],
        stats['total_liters'],
        stats['total_cost'],
        stats['avg_consumption'],
        stats['cost_per_km'])
    end
  end

  def export_csv(filename)
    CSV.open(filename, 'w') do |csv|
      csv << ['Plate', 'Name', 'Model', 'Date', 'Mileage', 'Liters', 'Price', 'Total']
      @cars.each do |plate, car|
        car['refuels'].each do |r|
          csv << [plate, car['name'], car['model'], r['date'], r['mileage'], r['liters'], r['price'], r['total']]
        end
      end
    end
    puts "Отчёт экспортирован в #{filename}"
  rescue => e
    puts "Ошибка экспорта: #{e.message}"
  end

  def save_data
    File.write(DATA_FILE, JSON.pretty_generate(@cars))
    puts "Данные сохранены."
  end

  def load_data
    return unless File.exist?(DATA_FILE)
    begin
      @cars = JSON.parse(File.read(DATA_FILE))
      puts "Данные загружены."
    rescue => e
      puts "Ошибка загрузки: #{e.message}"
    end
  end
end

def read_line(prompt)
  print prompt
  gets.chomp.strip
end

def read_float(prompt)
  loop do
    print prompt
    input = gets.chomp.strip
    begin
      return Float(input)
    rescue ArgumentError
      puts "Введите корректное число."
    end
  end
end

app = FuelStats.new
loop do
  puts "\n=== Учет топлива (статистика расхода) ==="
  puts "1. Добавить автомобиль"
  puts "2. Добавить заправку"
  puts "3. Список автомобилей"
  puts "4. Статистика по автомобилю"
  puts "5. Сравнение автомобилей"
  puts "6. Экспорт отчёта (CSV)"
  puts "7. Сохранить данные"
  puts "8. Загрузить данные"
  puts "9. Выход"
  choice = read_line("Выберите действие: ")

  case choice
  when '1'
    plate = read_line("Госномер: ")
    name = read_line("Марка: ")
    model = read_line("Модель: ")
    app.add_car(plate, name, model)
  when '2'
    plate = read_line("Госномер: ")
    date = read_line("Дата (ГГГГ-ММ-ДД): ")
    mileage = read_float("Пробег (км): ")
    liters = read_float("Количество литров: ")
    price = read_float("Цена за литр: ")
    app.add_refuel(plate, date, mileage, liters, price)
  when '3'
    app.show_cars
  when '4'
    plate = read_line("Госномер: ")
    app.show_stats(plate)
  when '5'
    app.compare_cars
  when '6'
    app.export_csv('report.csv')
  when '7'
    app.save_data
  when '8'
    app.load_data
  when '9'
    puts "До свидания!"
    break
  else
    puts "Неверный выбор."
  end
end
