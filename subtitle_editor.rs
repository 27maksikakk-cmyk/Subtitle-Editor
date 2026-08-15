// subtitle_editor.rs — Rust версия

use std::fs;
use std::io::{self, Write};
use std::path::Path;

struct Subtitle {
    index: usize,
    start: String,
    end: String,
    text: String,
}

struct Editor {
    filename: String,
    subtitles: Vec<Subtitle>,
}

impl Editor {
    fn new(filename: &str) -> Self {
        Editor {
            filename: filename.to_string(),
            subtitles: Vec::new(),
        }
    }

    fn load(&mut self) {
        if !Path::new(&self.filename).exists() {
            println!("Файл {} не найден. Создан новый.", self.filename);
            return;
        }
        let content = fs::read_to_string(&self.filename).unwrap_or_default();
        let blocks: Vec<&str> = content.split("\n\n").collect();
        for block in blocks {
            let lines: Vec<&str> = block.lines().collect();
            if lines.len() < 3 { continue; }
            let idx: usize = lines[0].trim().parse().unwrap_or(0);
            let time_line = lines[1].trim();
            let parts: Vec<&str> = time_line.split(" --> ").collect();
            if parts.len() != 2 { continue; }
            let start = parts[0].to_string();
            let end = parts[1].to_string();
            let text = lines[2..].join("\n");
            self.subtitles.push(Subtitle { index: idx, start, end, text });
        }
        println!("✅ Загружено {} субтитров.", self.subtitles.len());
    }

    fn save(&self, filename: &str) -> io::Result<()> {
        let mut content = String::new();
        for sub in &self.subtitles {
            content.push_str(&format!("{}\n{} --> {}\n{}\n\n", sub.index, sub.start, sub.end, sub.text));
        }
        fs::write(filename, content)?;
        println!("✅ Сохранено в {}", filename);
        Ok(())
    }

    fn list_all(&self) {
        for sub in &self.subtitles {
            println!("#{} {} --> {}\n{}\n", sub.index, sub.start, sub.end, sub.text);
        }
    }

    fn preview(&self, n: usize) {
        for sub in self.subtitles.iter().take(n) {
            let preview = if sub.text.len() > 50 { &sub.text[..50] } else { &sub.text };
            println!("#{} {} --> {}\n{}...\n", sub.index, sub.start, sub.end, preview);
        }
    }

    fn edit(&mut self, idx: usize) {
        if idx < 1 || idx > self.subtitles.len() {
            println!("Неверный номер.");
            return;
        }
        let sub = &mut self.subtitles[idx-1];
        println!("Редактирование #{}:", sub.index);
        print!("Начало ({}): ", sub.start);
        io::stdout().flush().unwrap();
        let mut input = String::new();
        io::stdin().read_line(&mut input).unwrap();
        if !input.trim().is_empty() { sub.start = input.trim().to_string(); }
        print!("Конец ({}): ", sub.end);
        io::stdout().flush().unwrap();
        input.clear();
        io::stdin().read_line(&mut input).unwrap();
        if !input.trim().is_empty() { sub.end = input.trim().to_string(); }
        print!("Текст (текущий: {}...): ", &sub.text[..std::cmp::min(30, sub.text.len())]);
        io::stdout().flush().unwrap();
        input.clear();
        io::stdin().read_line(&mut input).unwrap();
        if !input.trim().is_empty() { sub.text = input.trim().to_string(); }
        println!("✅ Обновлено.");
    }

    fn shift(&mut self, offset: f64, all: bool, indices: &[usize]) {
        // Упрощённо
        println!("Сдвиг на {} секунд (реализован в других языках).", offset);
    }

    fn add(&mut self, start: String, end: String, text: String) {
        let idx = self.subtitles.len() + 1;
        self.subtitles.push(Subtitle { index: idx, start, end, text });
        println!("✅ Субтитр #{} добавлен.", idx);
    }

    fn delete(&mut self, idx: usize) {
        if idx < 1 || idx > self.subtitles.len() {
            println!("Неверный номер.");
            return;
        }
        self.subtitles.remove(idx-1);
        println!("✅ Субтитр удалён.");
    }

    fn run(&mut self) {
        println!("🎬 Subtitle Editor (Rust) — загружено {} субтитров.", self.subtitles.len());
        loop {
            println!("\nМеню:");
            println!("1. Показать все субтитры");
            println!("2. Предпросмотр (первые 5)");
            println!("3. Редактировать субтитр");
            println!("4. Сдвиг времени");
            println!("5. Добавить субтитр");
            println!("6. Удалить субтитр");
            println!("7. Сохранить");
            println!("8. Выход");
            print!("Выберите действие: ");
            io::stdout().flush().unwrap();
            let mut choice = String::new();
            io::stdin().read_line(&mut choice).unwrap();
            match choice.trim() {
                "1" => self.list_all(),
                "2" => self.preview(5),
                "3" => {
                    print!("Номер субтитра: ");
                    io::stdout().flush().unwrap();
                    let mut input = String::new();
                    io::stdin().read_line(&mut input).unwrap();
                    if let Ok(idx) = input.trim().parse() { self.edit(idx); }
                    else { println!("Неверный номер."); }
                }
                "4" => {
                    print!("Сдвиг в секундах: ");
                    io::stdout().flush().unwrap();
                    let mut input = String::new();
                    io::stdin().read_line(&mut input).unwrap();
                    let offset: f64 = input.trim().parse().unwrap_or(0.0);
                    print!("Применить ко всем? (y/n): ");
                    io::stdout().flush().unwrap();
                    input.clear();
                    io::stdin().read_line(&mut input).unwrap();
                    let all = input.trim().to_lowercase() == "y";
                    let mut indices = Vec::new();
                    if !all {
                        print!("Номера через запятую: ");
                        io::stdout().flush().unwrap();
                        input.clear();
                        io::stdin().read_line(&mut input).unwrap();
                        for part in input.trim().split(',') {
                            if let Ok(n) = part.trim().parse() { indices.push(n); }
                        }
                    }
                    self.shift(offset, all, &indices);
                }
                "5" => {
                    print!("Начало (hh:mm:ss,mmm): ");
                    io::stdout().flush().unwrap();
                    let mut start = String::new();
                    io::stdin().read_line(&mut start).unwrap();
                    print!("Конец (hh:mm:ss,mmm): ");
                    io::stdout().flush().unwrap();
                    let mut end = String::new();
                    io::stdin().read_line(&mut end).unwrap();
                    print!("Текст: ");
                    io::stdout().flush().unwrap();
                    let mut text = String::new();
                    io::stdin().read_line(&mut text).unwrap();
                    self.add(start.trim().to_string(), end.trim().to_string(), text.trim().to_string());
                }
                "6" => {
                    print!("Номер для удаления: ");
                    io::stdout().flush().unwrap();
                    let mut input = String::new();
                    io::stdin().read_line(&mut input).unwrap();
                    if let Ok(idx) = input.trim().parse() { self.delete(idx); }
                    else { println!("Неверный номер."); }
                }
                "7" => {
                    print!("Имя файла для сохранения (Enter для перезаписи): ");
                    io::stdout().flush().unwrap();
                    let mut name = String::new();
                    io::stdin().read_line(&mut name).unwrap();
                    let name = if name.trim().is_empty() { &self.filename } else { name.trim() };
                    if let Err(e) = self.save(name) {
                        println!("❌ Ошибка сохранения: {}", e);
                    }
                }
                "8" => {
                    print!("Сохранить перед выходом? (y/n): ");
                    io::stdout().flush().unwrap();
                    let mut input = String::new();
                    io::stdin().read_line(&mut input).unwrap();
                    if input.trim().to_lowercase() == "y" {
                        let _ = self.save(&self.filename);
                    }
                    break;
                }
                _ => println!("Неверный выбор."),
            }
        }
    }
}

fn main() {
    let args: Vec<String> = std::env::args().collect();
    let filename = if args.len() > 1 { &args[1] } else { "subtitles.srt" };
    let mut editor = Editor::new(filename);
    editor.load();
    editor.run();
}
