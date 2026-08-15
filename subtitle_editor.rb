# subtitle_editor.rb — Ruby версия

class Subtitle
  attr_accessor :index, :start, :end, :text

  def initialize(index, start, end_time, text)
    @index = index
    @start = start
    @end = end_time
    @text = text
  end

  def to_s
    "#{@index}\n#{@start} --> #{@end}\n#{@text}\n"
  end
end

class SubtitleEditor
  def initialize(filename)
    @filename = filename
    @subtitles = []
    load
  end

  def load
    unless File.exist?(@filename)
      puts "Файл #{@filename} не найден. Создан новый."
      return
    end
    content = File.read(@filename, encoding: 'UTF-8')
    blocks = content.strip.split("\n\n")
    blocks.each do |block|
      lines = block.split("\n")
      next if lines.size < 3
      idx = lines[0].strip.to_i
      time_line = lines[1].strip
      start_str, end_str = time_line.split(' --> ')
      text = lines[2..-1].join("\n")
      @subtitles << Subtitle.new(idx, start_str, end_str, text)
    end
    puts "✅ Загружено #{@subtitles.size} субтитров."
  end

  def save(filename = nil)
    filename ||= @filename
    File.open(filename, 'w:UTF-8') do |f|
      @subtitles.each { |sub| f.puts sub; f.puts }
    end
    puts "✅ Сохранено в #{filename}"
  end

  def list_all
    @subtitles.each { |sub| puts sub; puts }
  end

  def preview(count = 5)
    @subtitles.first(count).each do |sub|
      preview_text = sub.text.length > 50 ? sub.text[0...50] + '...' : sub.text
      puts "#{sub.index} #{sub.start} --> #{sub.end}\n#{preview_text}\n"
    end
  end

  def edit(idx)
    if idx < 1 || idx > @subtitles.size
      puts "Неверный номер."
      return
    end
    sub = @subtitles[idx-1]
    puts "Редактирование ##{sub.index}:"
    print "Начало (#{sub.start}): "
    input = gets.chomp
    sub.start = input unless input.empty?
    print "Конец (#{sub.end}): "
    input = gets.chomp
    sub.end = input unless input.empty?
    print "Текст (текущий: #{sub.text[0...30]}...): "
    input = gets.chomp
    sub.text = input unless input.empty?
    puts "✅ Обновлено."
  end

  def shift(offset, all, indices)
    # Упрощённо (без парсинга времени)
    puts "Сдвиг на #{offset} секунд (реализован в других языках)."
  end

  def add(start, end_time, text)
    idx = @subtitles.size + 1
    @subtitles << Subtitle.new(idx, start, end_time, text)
    puts "✅ Субтитр ##{idx} добавлен."
  end

  def delete(idx)
    if idx < 1 || idx > @subtitles.size
      puts "Неверный номер."
      return
    end
    @subtitles.delete_at(idx-1)
    puts "✅ Субтитр удалён."
  end

  def run
    puts "🎬 Subtitle Editor (Ruby) — загружено #{@subtitles.size} субтитров."
    loop do
      puts "\nМеню:"
      puts "1. Показать все субтитры"
      puts "2. Предпросмотр (первые 5)"
      puts "3. Редактировать субтитр"
      puts "4. Сдвиг времени"
      puts "5. Добавить субтитр"
      puts "6. Удалить субтитр"
      puts "7. Сохранить"
      puts "8. Выход"
      print "Выберите действие: "
      choice = gets.chomp

      case choice
      when "1" then list_all
      when "2" then preview
      when "3"
        print "Номер субтитра: "
        idx = gets.chomp.to_i
        edit(idx)
      when "4"
        print "Сдвиг в секундах: "
        offset = gets.chomp.to_f
        print "Применить ко всем? (y/n): "
        all = gets.chomp.downcase == 'y'
        indices = []
        unless all
          print "Номера через запятую: "
          indices = gets.chomp.split(',').map(&:to_i)
        end
        shift(offset, all, indices)
      when "5"
        print "Начало (hh:mm:ss,mmm): "
        start = gets.chomp
        print "Конец (hh:mm:ss,mmm): "
        end_time = gets.chomp
        print "Текст: "
        text = gets.chomp
        add(start, end_time, text)
      when "6"
        print "Номер для удаления: "
        idx = gets.chomp.to_i
        delete(idx)
      when "7"
        print "Имя файла для сохранения (Enter для перезаписи): "
        name = gets.chomp
        name = nil if name.empty?
        save(name)
      when "8"
        print "Сохранить перед выходом? (y/n): "
        if gets.chomp.downcase == 'y'
          save
        end
        break
      else
        puts "Неверный выбор."
      end
    end
  end
end

if ARGV.empty?
  print "Введите имя SRT-файла: "
  filename = gets.chomp
  filename = "subtitles.srt" if filename.empty?
else
  filename = ARGV[0]
end

editor = SubtitleEditor.new(filename)
editor.run
