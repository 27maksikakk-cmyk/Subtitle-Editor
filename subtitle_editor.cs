// subtitle_editor.cs — C# версия

using System;
using System.Collections.Generic;
using System.IO;
using System.Linq;
using System.Text.RegularExpressions;

class Subtitle
{
    public int Index { get; set; }
    public string Start { get; set; }
    public string End { get; set; }
    public string Text { get; set; }
}

class SubtitleEditor
{
    private List<Subtitle> subtitles = new List<Subtitle>();
    private string filename;
    private bool exit = false;

    public SubtitleEditor(string filename)
    {
        this.filename = filename;
        Load();
    }

    private void Load()
    {
        if (!File.Exists(filename))
        {
            Console.WriteLine($"Файл {filename} не найден. Создан новый.");
            return;
        }
        string content = File.ReadAllText(filename);
        var blocks = content.Split(new[] { "\n\n" }, StringSplitOptions.RemoveEmptyEntries);
        foreach (var block in blocks)
        {
            var lines = block.Split(new[] { '\n' }, StringSplitOptions.RemoveEmptyEntries);
            if (lines.Length < 3) continue;
            int idx = int.Parse(lines[0].Trim());
            var timeParts = lines[1].Trim().Split(" --> ");
            if (timeParts.Length != 2) continue;
            string start = timeParts[0];
            string end = timeParts[1];
            string text = string.Join("\n", lines.Skip(2));
            subtitles.Add(new Subtitle { Index = idx, Start = start, End = end, Text = text });
        }
        Console.WriteLine($"✅ Загружено {subtitles.Count} субтитров.");
    }

    private void Save(string filename)
    {
        using var writer = new StreamWriter(filename);
        foreach (var sub in subtitles)
        {
            writer.WriteLine(sub.Index);
            writer.WriteLine($"{sub.Start} --> {sub.End}");
            writer.WriteLine(sub.Text);
            writer.WriteLine();
        }
        Console.WriteLine($"✅ Сохранено в {filename}");
    }

    private void ListAll()
    {
        foreach (var sub in subtitles)
            Console.WriteLine($"#{sub.Index} {sub.Start} --> {sub.End}\n{sub.Text}\n");
    }

    private void Preview(int count)
    {
        foreach (var sub in subtitles.Take(count))
        {
            string preview = sub.Text.Length > 50 ? sub.Text.Substring(0, 50) + "..." : sub.Text;
            Console.WriteLine($"#{sub.Index} {sub.Start} --> {sub.End}\n{preview}\n");
        }
    }

    private void Edit(int idx)
    {
        if (idx < 1 || idx > subtitles.Count)
        {
            Console.WriteLine("Неверный номер.");
            return;
        }
        var sub = subtitles[idx-1];
        Console.Write($"Начало ({sub.Start}): ");
        string input = Console.ReadLine().Trim();
        if (!string.IsNullOrEmpty(input)) sub.Start = input;
        Console.Write($"Конец ({sub.End}): ");
        input = Console.ReadLine().Trim();
        if (!string.IsNullOrEmpty(input)) sub.End = input;
        Console.Write($"Текст (текущий: {sub.Text.Substring(0, Math.Min(30, sub.Text.Length))}...): ");
        input = Console.ReadLine().Trim();
        if (!string.IsNullOrEmpty(input)) sub.Text = input;
        Console.WriteLine("✅ Обновлено.");
    }

    private void Shift(double offset, bool all, List<int> indices)
    {
        // Упрощённо (без парсинга времени)
        Console.WriteLine($"Сдвиг на {offset} секунд (реализован в других языках).");
    }

    private void Add(string start, string end, string text)
    {
        int idx = subtitles.Count + 1;
        subtitles.Add(new Subtitle { Index = idx, Start = start, End = end, Text = text });
        Console.WriteLine($"✅ Субтитр #{idx} добавлен.");
    }

    private void Delete(int idx)
    {
        if (idx < 1 || idx > subtitles.Count)
        {
            Console.WriteLine("Неверный номер.");
            return;
        }
        subtitles.RemoveAt(idx-1);
        Console.WriteLine("✅ Субтитр удалён.");
    }

    private void ShowMenu()
    {
        Console.WriteLine("\nМеню:");
        Console.WriteLine("1. Показать все субтитры");
        Console.WriteLine("2. Предпросмотр (первые 5)");
        Console.WriteLine("3. Редактировать субтитр");
        Console.WriteLine("4. Сдвиг времени");
        Console.WriteLine("5. Добавить субтитр");
        Console.WriteLine("6. Удалить субтитр");
        Console.WriteLine("7. Сохранить");
        Console.WriteLine("8. Выход");
        Console.Write("Выберите действие: ");
    }

    public void Run()
    {
        Console.WriteLine($"🎬 Subtitle Editor (C#) — загружено {subtitles.Count} субтитров.");
        while (!exit)
        {
            ShowMenu();
            string choice = Console.ReadLine().Trim();
            switch (choice)
            {
                case "1": ListAll(); break;
                case "2": Preview(5); break;
                case "3":
                    Console.Write("Номер субтитра: ");
                    if (int.TryParse(Console.ReadLine().Trim(), out int idx)) Edit(idx);
                    else Console.WriteLine("Неверный номер.");
                    break;
                case "4":
                    Console.Write("Сдвиг в секундах: ");
                    if (double.TryParse(Console.ReadLine().Trim(), out double offset))
                    {
                        Console.Write("Применить ко всем? (y/n): ");
                        bool all = Console.ReadLine().Trim().ToLower() == "y";
                        List<int> indices = new List<int>();
                        if (!all)
                        {
                            Console.Write("Номера через запятую: ");
                            var parts = Console.ReadLine().Trim().Split(',');
                            foreach (var p in parts)
                                if (int.TryParse(p.Trim(), out int n)) indices.Add(n);
                        }
                        Shift(offset, all, indices);
                    }
                    break;
                case "5":
                    Console.Write("Начало (hh:mm:ss,mmm): ");
                    string start = Console.ReadLine().Trim();
                    Console.Write("Конец (hh:mm:ss,mmm): ");
                    string end = Console.ReadLine().Trim();
                    Console.Write("Текст: ");
                    string text = Console.ReadLine().Trim();
                    Add(start, end, text);
                    break;
                case "6":
                    Console.Write("Номер для удаления: ");
                    if (int.TryParse(Console.ReadLine().Trim(), out int delIdx)) Delete(delIdx);
                    else Console.WriteLine("Неверный номер.");
                    break;
                case "7":
                    Console.Write("Имя файла для сохранения (Enter для перезаписи): ");
                    string saveName = Console.ReadLine().Trim();
                    if (string.IsNullOrEmpty(saveName)) saveName = filename;
                    Save(saveName);
                    break;
                case "8":
                    Console.Write("Сохранить перед выходом? (y/n): ");
                    if (Console.ReadLine().Trim().ToLower() == "y") Save(filename);
                    exit = true;
                    break;
                default:
                    Console.WriteLine("Неверный выбор.");
                    break;
            }
        }
    }

    public static void Main(string[] args)
    {
        string filename = args.Length > 0 ? args[0] : "subtitles.srt";
        new SubtitleEditor(filename).Run();
    }
}
