// subtitle_editor.js — JavaScript версия

const fs = require('fs');
const readline = require('readline');

const rl = readline.createInterface({
    input: process.stdin,
    output: process.stdout
});

class Subtitle {
    constructor(index, start, end, text) {
        this.index = index;
        this.start = start;
        this.end = end;
        this.text = text;
    }
}

class Editor {
    constructor(filename) {
        this.filename = filename;
        this.subtitles = [];
        this.load();
    }

    load() {
        if (!fs.existsSync(this.filename)) {
            console.log(`Файл ${this.filename} не найден. Создан новый.`);
            return;
        }
        const content = fs.readFileSync(this.filename, 'utf8');
        const blocks = content.trim().split(/\n\s*\n/);
        for (const block of blocks) {
            const lines = block.split('\n');
            if (lines.length < 3) continue;
            const idx = parseInt(lines[0].trim());
            const timeLine = lines[1].trim();
            const [start, end] = timeLine.split(' --> ');
            const text = lines.slice(2).join('\n');
            this.subtitles.push(new Subtitle(idx, start, end, text));
        }
    }

    save(filename) {
        if (!filename) filename = this.filename;
        let content = '';
        for (const sub of this.subtitles) {
            content += `${sub.index}\n${sub.start} --> ${sub.end}\n${sub.text}\n\n`;
        }
        fs.writeFileSync(filename, content);
        console.log(`✅ Сохранено в ${filename}`);
    }

    listAll() {
        for (const sub of this.subtitles) {
            console.log(`#${sub.index} ${sub.start} --> ${sub.end}\n${sub.text}\n`);
        }
    }

    preview(count = 5) {
        for (const sub of this.subtitles.slice(0, count)) {
            console.log(`#${sub.index} ${sub.start} --> ${sub.end}\n${sub.text.slice(0, 50)}...\n`);
        }
    }

    edit(idx) {
        if (idx < 1 || idx > this.subtitles.length) {
            console.log('Неверный номер.');
            return;
        }
        const sub = this.subtitles[idx-1];
        console.log(`Редактирование #${sub.index}:`);
        this.question(`Начало (${sub.start}): `, (newStart) => {
            if (newStart.trim()) sub.start = newStart.trim();
            this.question(`Конец (${sub.end}): `, (newEnd) => {
                if (newEnd.trim()) sub.end = newEnd.trim();
                this.question(`Текст (текущий: ${sub.text.slice(0, 30)}...): `, (newText) => {
                    if (newText.trim()) sub.text = newText.trim();
                    console.log('✅ Обновлено.');
                    this.showMenu();
                });
            });
        });
    }

    shift(offset, all, indices) {
        const shiftTime = (timeStr, offset) => {
            // Упрощённый сдвиг: парсим и добавляем секунды
            const parts = timeStr.replace(',', '.').split(':');
            const hours = parseInt(parts[0]);
            const minutes = parseInt(parts[1]);
            const seconds = parseFloat(parts[2]);
            let totalSec = hours * 3600 + minutes * 60 + seconds + offset;
            if (totalSec < 0) totalSec = 0;
            const h = Math.floor(totalSec / 3600);
            const m = Math.floor((totalSec % 3600) / 60);
            const s = totalSec % 60;
            const ms = Math.round((s % 1) * 1000);
            const secs = Math.floor(s);
            return `${String(h).padStart(2,'0')}:${String(m).padStart(2,'0')}:${String(secs).padStart(2,'0')},${String(ms).padStart(3,'0')}`;
        };

        const subs = all ? this.subtitles : indices.map(i => this.subtitles[i-1]).filter(Boolean);
        for (const sub of subs) {
            sub.start = shiftTime(sub.start, offset);
            sub.end = shiftTime(sub.end, offset);
        }
        console.log(`✅ Сдвиг на ${offset} секунд применён к ${subs.length} субтитрам.`);
        this.showMenu();
    }

    add(start, end, text) {
        const idx = this.subtitles.length + 1;
        this.subtitles.push(new Subtitle(idx, start, end, text));
        console.log(`✅ Субтитр #${idx} добавлен.`);
        this.showMenu();
    }

    delete(idx) {
        if (idx < 1 || idx > this.subtitles.length) {
            console.log('Неверный номер.');
            return;
        }
        this.subtitles.splice(idx-1, 1);
        console.log(`✅ Субтитр удалён.`);
        this.showMenu();
    }

    question(q, cb) {
        rl.question(q, cb);
    }

    showMenu() {
        console.log('\nМеню:');
        console.log('1. Показать все субтитры');
        console.log('2. Предпросмотр (первые 5)');
        console.log('3. Редактировать субтитр');
        console.log('4. Сдвиг времени');
        console.log('5. Добавить субтитр');
        console.log('6. Удалить субтитр');
        console.log('7. Сохранить');
        console.log('8. Выход');
        this.question('Выберите действие: ', (choice) => {
            this.handleChoice(choice.trim());
        });
    }

    handleChoice(choice) {
        switch (choice) {
            case '1': this.listAll(); this.showMenu(); break;
            case '2': this.preview(); this.showMenu(); break;
            case '3':
                this.question('Номер субтитра: ', (idx) => {
                    this.edit(parseInt(idx));
                });
                break;
            case '4':
                this.question('Сдвиг в секундах: ', (offset) => {
                    offset = parseFloat(offset);
                    this.question('Применить ко всем? (y/n): ', (all) => {
                        all = all.trim().toLowerCase() === 'y';
                        if (!all) {
                            this.question('Номера через запятую: ', (indices) => {
                                const idxs = indices.split(',').map(s => parseInt(s.trim())).filter(n => !isNaN(n));
                                this.shift(offset, false, idxs);
                            });
                        } else {
                            this.shift(offset, true, []);
                        }
                    });
                });
                break;
            case '5':
                this.question('Начало (hh:mm:ss,mmm): ', (start) => {
                    this.question('Конец (hh:mm:ss,mmm): ', (end) => {
                        this.question('Текст: ', (text) => {
                            this.add(start.trim(), end.trim(), text.trim());
                        });
                    });
                });
                break;
            case '6':
                this.question('Номер для удаления: ', (idx) => {
                    this.delete(parseInt(idx));
                });
                break;
            case '7':
                this.question('Имя файла для сохранения (Enter для перезаписи): ', (name) => {
                    this.save(name.trim() || null);
                    this.showMenu();
                });
                break;
            case '8':
                this.question('Сохранить перед выходом? (y/n): ', (save) => {
                    if (save.trim().toLowerCase() === 'y') this.save();
                    rl.close();
                });
                break;
            default:
                console.log('Неверный выбор.');
                this.showMenu();
        }
    }

    run() {
        console.log(`🎬 Subtitle Editor (JavaScript) — загружено ${this.subtitles.length} субтитров.`);
        this.showMenu();
    }
}

const args = process.argv.slice(2);
const filename = args[0] || 'subtitles.srt';
const editor = new Editor(filename);
editor.run();
