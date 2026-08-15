// subtitle_editor.go — Go версия

package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Subtitle struct {
	Index int
	Start string
	End   string
	Text  string
}

type Editor struct {
	Filename  string
	Subtitles []Subtitle
}

func NewEditor(filename string) *Editor {
	return &Editor{Filename: filename, Subtitles: []Subtitle{}}
}

func (e *Editor) Load() error {
	data, err := os.ReadFile(e.Filename)
	if err != nil {
		return err
	}
	blocks := strings.Split(string(data), "\n\n")
	for _, block := range blocks {
		lines := strings.Split(strings.TrimSpace(block), "\n")
		if len(lines) < 3 {
			continue
		}
		idx, _ := strconv.Atoi(strings.TrimSpace(lines[0]))
		timeLine := strings.TrimSpace(lines[1])
		parts := strings.Split(timeLine, " --> ")
		if len(parts) != 2 {
			continue
		}
		text := strings.Join(lines[2:], "\n")
		e.Subtitles = append(e.Subtitles, Subtitle{Index: idx, Start: parts[0], End: parts[1], Text: text})
	}
	return nil
}

func (e *Editor) Save(filename string) error {
	var sb strings.Builder
	for _, sub := range e.Subtitles {
		sb.WriteString(fmt.Sprintf("%d\n%s --> %s\n%s\n\n", sub.Index, sub.Start, sub.End, sub.Text))
	}
	return os.WriteFile(filename, []byte(sb.String()), 0644)
}

func (e *Editor) ListAll() {
	for _, sub := range e.Subtitles {
		fmt.Printf("#%d %s --> %s\n%s\n\n", sub.Index, sub.Start, sub.End, sub.Text)
	}
}

func (e *Editor) Preview(n int) {
	if n > len(e.Subtitles) {
		n = len(e.Subtitles)
	}
	for i := 0; i < n; i++ {
		sub := e.Subtitles[i]
		fmt.Printf("#%d %s --> %s\n%s...\n\n", sub.Index, sub.Start, sub.End, sub.Text[:min(50, len(sub.Text))])
	}
}

func min(a, b int) int { if a < b { return a }; return b }

func (e *Editor) Edit(idx int) {
	if idx < 1 || idx > len(e.Subtitles) {
		fmt.Println("Неверный номер.")
		return
	}
	sub := &e.Subtitles[idx-1]
	reader := bufio.NewReader(os.Stdin)
	fmt.Printf("Начало (%s): ", sub.Start)
	input, _ := reader.ReadString('\n')
	if input = strings.TrimSpace(input); input != "" {
		sub.Start = input
	}
	fmt.Printf("Конец (%s): ", sub.End)
	input, _ = reader.ReadString('\n')
	if input = strings.TrimSpace(input); input != "" {
		sub.End = input
	}
	fmt.Printf("Текст (текущий: %s...): ", sub.Text[:min(30, len(sub.Text))])
	input, _ = reader.ReadString('\n')
	if input = strings.TrimSpace(input); input != "" {
		sub.Text = input
	}
	fmt.Println("✅ Обновлено.")
}

func (e *Editor) Shift(offset float64, all bool, indices []int) {
	if all {
		for i := range e.Subtitles {
			e.Subtitles[i].Start = shiftTime(e.Subtitles[i].Start, offset)
			e.Subtitles[i].End = shiftTime(e.Subtitles[i].End, offset)
		}
	} else {
		for _, idx := range indices {
			if idx >= 1 && idx <= len(e.Subtitles) {
				e.Subtitles[idx-1].Start = shiftTime(e.Subtitles[idx-1].Start, offset)
				e.Subtitles[idx-1].End = shiftTime(e.Subtitles[idx-1].End, offset)
			}
		}
	}
	fmt.Printf("✅ Сдвиг на %.2f секунд применён.\n", offset)
}

func shiftTime(timeStr string, offset float64) string {
	// Парсим время
	t, _ := time.Parse("15:04:05.000", strings.Replace(timeStr, ",", ".", 1))
	// Добавляем смещение
	newTime := t.Add(time.Duration(offset * float64(time.Second)))
	return newTime.Format("15:04:05.000") // заменяем . на ,
	return strings.Replace(newTime.Format("15:04:05.000"), ".", ",", 1)
}

func (e *Editor) Add(start, end, text string) {
	idx := len(e.Subtitles) + 1
	e.Subtitles = append(e.Subtitles, Subtitle{Index: idx, Start: start, End: end, Text: text})
	fmt.Printf("✅ Субтитр #%d добавлен.\n", idx)
}

func (e *Editor) Delete(idx int) {
	if idx < 1 || idx > len(e.Subtitles) {
		fmt.Println("Неверный номер.")
		return
	}
	e.Subtitles = append(e.Subtitles[:idx-1], e.Subtitles[idx:]...)
	fmt.Printf("✅ Субтитр удалён.\n")
}

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Введите имя SRT-файла (или нажмите Enter для subtitles.srt): ")
	filename, _ := reader.ReadString('\n')
	filename = strings.TrimSpace(filename)
	if filename == "" {
		filename = "subtitles.srt"
	}

	editor := NewEditor(filename)
	if err := editor.Load(); err != nil {
		fmt.Printf("Файл не найден или пуст. Создан новый.\n")
	}
	fmt.Printf("🎬 Subtitle Editor (Go) — загружено %d субтитров.\n", len(editor.Subtitles))

	for {
		fmt.Println("\nМеню:")
		fmt.Println("1. Показать все субтитры")
		fmt.Println("2. Предпросмотр (первые 5)")
		fmt.Println("3. Редактировать субтитр")
		fmt.Println("4. Сдвиг времени")
		fmt.Println("5. Добавить субтитр")
		fmt.Println("6. Удалить субтитр")
		fmt.Println("7. Сохранить")
		fmt.Println("8. Выход")
		fmt.Print("Выберите действие: ")
		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			editor.ListAll()
		case "2":
			editor.Preview(5)
		case "3":
			fmt.Print("Номер субтитра: ")
			input, _ := reader.ReadString('\n')
			idx, _ := strconv.Atoi(strings.TrimSpace(input))
			editor.Edit(idx)
		case "4":
			fmt.Print("Сдвиг в секундах (положительное — вперёд, отрицательное — назад): ")
			input, _ := reader.ReadString('\n')
			offset, _ := strconv.ParseFloat(strings.TrimSpace(input), 64)
			fmt.Print("Применить ко всем? (y/n): ")
			allInput, _ := reader.ReadString('\n')
			all := strings.TrimSpace(strings.ToLower(allInput)) == "y"
			var indices []int
			if !all {
				fmt.Print("Номера через запятую: ")
				idxInput, _ := reader.ReadString('\n')
				parts := strings.Split(strings.TrimSpace(idxInput), ",")
				for _, p := range parts {
					if i, err := strconv.Atoi(strings.TrimSpace(p)); err == nil {
						indices = append(indices, i)
					}
				}
			}
			editor.Shift(offset, all, indices)
		case "5":
			fmt.Print("Начало (hh:mm:ss,mmm): ")
			start, _ := reader.ReadString('\n')
			start = strings.TrimSpace(start)
			fmt.Print("Конец (hh:mm:ss,mmm): ")
			end, _ := reader.ReadString('\n')
			end = strings.TrimSpace(end)
			fmt.Print("Текст: ")
			text, _ := reader.ReadString('\n')
			text = strings.TrimSpace(text)
			editor.Add(start, end, text)
		case "6":
			fmt.Print("Номер для удаления: ")
			input, _ := reader.ReadString('\n')
			idx, _ := strconv.Atoi(strings.TrimSpace(input))
			editor.Delete(idx)
		case "7":
			fmt.Print("Имя файла для сохранения (Enter для перезаписи): ")
			saveName, _ := reader.ReadString('\n')
			saveName = strings.TrimSpace(saveName)
			if saveName == "" {
				saveName = editor.Filename
			}
			if err := editor.Save(saveName); err != nil {
				fmt.Printf("❌ Ошибка сохранения: %v\n", err)
			} else {
				fmt.Printf("✅ Сохранено в %s\n", saveName)
			}
		case "8":
			fmt.Print("Сохранить перед выходом? (y/n): ")
			saveAsk, _ := reader.ReadString('\n')
			if strings.TrimSpace(strings.ToLower(saveAsk)) == "y" {
				editor.Save(editor.Filename)
			}
			return
		default:
			fmt.Println("Неверный выбор.")
		}
	}
}
