

### 1. `subtitle_editor.py` (Python)

```python
# subtitle_editor.py — Python версия

import sys
import os
import re
from datetime import timedelta

class Subtitle:
    def __init__(self, index, start, end, text):
        self.index = index
        self.start = start
        self.end = end
        self.text = text

    def __str__(self):
        return f"{self.index}\n{self.start} --> {self.end}\n{self.text}\n"

class SubtitleEditor:
    def __init__(self, filename):
        self.filename = filename
        self.subtitles = []
        self.load()

    def load(self):
        if not os.path.exists(self.filename):
            print(f"Файл {self.filename} не найден. Создан новый.")
            return
        with open(self.filename, 'r', encoding='utf-8') as f:
            content = f.read().strip()
        blocks = re.split(r'\n\s*\n', content)
        for block in blocks:
            lines = block.splitlines()
            if len(lines) < 3:
                continue
            idx = int(lines[0].strip())
            time_line = lines[1].strip()
            start_str, end_str = time_line.split(' --> ')
            text = '\n'.join(lines[2:])
            self.subtitles.append(Subtitle(idx, start_str, end_str, text))

    def save(self, filename=None):
        if filename is None:
            filename = self.filename
        with open(filename, 'w', encoding='utf-8') as f:
            for sub in self.subtitles:
                f.write(str(sub) + '\n')
        print(f"✅ Сохранено в {filename}")

    def list_all(self):
        for sub in self.subtitles:
            print(f"#{sub.index} {sub.start} --> {sub.end}\n{sub.text}\n")

    def preview(self, count=5):
        for sub in self.subtitles[:count]:
            print(f"#{sub.index} {sub.start} --> {sub.end}\n{sub.text[:50]}...")

    def edit(self, idx):
        if idx < 1 or idx > len(self.subtitles):
            print("Неверный номер.")
            return
        sub = self.subtitles[idx-1]
        print(f"Редактирование #{sub.index}:")
        new_start = input(f"Начало ({sub.start}): ").strip() or sub.start
        new_end = input(f"Конец ({sub.end}): ").strip() or sub.end
        new_text = input(f"Текст (текущий: {sub.text[:30]}...): ").strip() or sub.text
        sub.start = new_start
        sub.end = new_end
        sub.text = new_text
        print("✅ Обновлено.")

    def shift_time(self, offset_seconds, all_subtitles=True, indices=None):
        def shift_time_str(time_str, delta):
            # Преобразуем в timedelta
            parts = time_str.replace(',', '.').split(':')
            hours = int(parts[0])
            minutes = int(parts[1])
            sec = float(parts[2])
            dt = timedelta(hours=hours, minutes=minutes, seconds=sec)
            dt += timedelta(seconds=delta)
            # Форматируем обратно
            total_seconds = int(dt.total_seconds())
            ms = int((dt.total_seconds() - total_seconds) * 1000)
            h = total_seconds // 3600
            m = (total_seconds % 3600) // 60
            s = total_seconds % 60
            return f"{h:02d}:{m:02d}:{s:02d},{ms:03d}"

        if all_subtitles:
            subs = self.subtitles
        else:
            subs = [self.subtitles[i-1] for i in indices if 1 <= i <= len(self.subtitles)]

        for sub in subs:
            sub.start = shift_time_str(sub.start, offset_seconds)
            sub.end = shift_time_str(sub.end, offset_seconds)
        print(f"✅ Сдвиг на {offset_seconds} секунд применён к {len(subs)} субтитрам.")

    def add(self, start, end, text):
        idx = len(self.subtitles) + 1
        self.subtitles.append(Subtitle(idx, start, end, text))
        print(f"✅ Субтитр #{idx} добавлен.")

    def delete(self, idx):
        if idx < 1 or idx > len(self.subtitles):
            print("Неверный номер.")
            return
        removed = self.subtitles.pop(idx-1)
        print(f"✅ Удалён субтитр #{removed.index}")

def main():
    if len(sys.argv) > 1:
        filename = sys.argv[1]
    else:
        filename = input("Введите имя SRT-файла: ").strip()
        if not filename:
            filename = "subtitles.srt"

    editor = SubtitleEditor(filename)
    print(f"🎬 Subtitle Editor (Python) — загружено {len(editor.subtitles)} субтитров.")

    while True:
        print("\nМеню:")
        print("1. Показать все субтитры")
        print("2. Предпросмотр (первые 5)")
        print("3. Редактировать субтитр")
        print("4. Сдвиг времени")
        print("5. Добавить субтитр")
        print("6. Удалить субтитр")
        print("7. Сохранить")
        print("8. Выход")
        choice = input("Выберите действие: ").strip()

        if choice == '1':
            editor.list_all()
        elif choice == '2':
            editor.preview()
        elif choice == '3':
            idx = int(input("Номер субтитра: "))
            editor.edit(idx)
        elif choice == '4':
            offset = float(input("Сдвиг в секундах (положительное — вперёд, отрицательное — назад): "))
            all_subs = input("Применить ко всем? (y/n): ").strip().lower() == 'y'
            if all_subs:
                editor.shift_time(offset, all_subtitles=True)
            else:
                indices = list(map(int, input("Номера через запятую: ").split(',')))
                editor.shift_time(offset, all_subtitles=False, indices=indices)
        elif choice == '5':
            start = input("Начало (hh:mm:ss,mmm): ")
            end = input("Конец (hh:mm:ss,mmm): ")
            text = input("Текст: ")
            editor.add(start, end, text)
        elif choice == '6':
            idx = int(input("Номер для удаления: "))
            editor.delete(idx)
        elif choice == '7':
            editor.save()
        elif choice == '8':
            save_ask = input("Сохранить перед выходом? (y/n): ").strip().lower()
            if save_ask == 'y':
                editor.save()
            break
        else:
            print("Неверный выбор.")

if __name__ == "__main__":
    main()
