<?php
// subtitle_editor.php — PHP версия

class Subtitle {
    public $index;
    public $start;
    public $end;
    public $text;

    public function __construct($index, $start, $end, $text) {
        $this->index = $index;
        $this->start = $start;
        $this->end = $end;
        $this->text = $text;
    }

    public function __toString() {
        return "{$this->index}\n{$this->start} --> {$this->end}\n{$this->text}\n";
    }
}

class SubtitleEditor {
    private $filename;
    private $subtitles = [];

    public function __construct($filename) {
        $this->filename = $filename;
        $this->load();
    }

    private function load() {
        if (!file_exists($this->filename)) {
            echo "Файл {$this->filename} не найден. Создан новый.\n";
            return;
        }
        $content = file_get_contents($this->filename);
        $blocks = explode("\n\n", trim($content));
        foreach ($blocks as $block) {
            $lines = explode("\n", $block);
            if (count($lines) < 3) continue;
            $idx = (int) trim($lines[0]);
            $timeLine = trim($lines[1]);
            $parts = explode(' --> ', $timeLine);
            if (count($parts) != 2) continue;
            $start = $parts[0];
            $end = $parts[1];
            $text = implode("\n", array_slice($lines, 2));
            $this->subtitles[] = new Subtitle($idx, $start, $end, $text);
        }
        echo "✅ Загружено " . count($this->subtitles) . " субтитров.\n";
    }

    private function save($filename = null) {
        if ($filename === null) $filename = $this->filename;
        $content = '';
        foreach ($this->subtitles as $sub) {
            $content .= (string) $sub . "\n";
        }
        file_put_contents($filename, $content);
        echo "✅ Сохранено в {$filename}\n";
    }

    private function listAll() {
        foreach ($this->subtitles as $sub) {
            echo (string) $sub . "\n";
        }
    }

    private function preview($count = 5) {
        $i = 0;
        foreach ($this->subtitles as $sub) {
            if ($i++ >= $count) break;
            $preview = strlen($sub->text) > 50 ? substr($sub->text, 0, 50) . '...' : $sub->text;
            echo "#{$sub->index} {$sub->start} --> {$sub->end}\n{$preview}\n\n";
        }
    }

    private function edit($idx) {
        if ($idx < 1 || $idx > count($this->subtitles)) {
            echo "Неверный номер.\n";
            return;
        }
        $sub = $this->subtitles[$idx-1];
        echo "Редактирование #{$sub->index}:\n";
        echo "Начало ({$sub->start}): ";
        $input = trim(fgets(STDIN));
        if (!empty($input)) $sub->start = $input;
        echo "Конец ({$sub->end}): ";
        $input = trim(fgets(STDIN));
        if (!empty($input)) $sub->end = $input;
        echo "Текст (текущий: " . substr($sub->text, 0, 30) . "...): ";
        $input = trim(fgets(STDIN));
        if (!empty($input)) $sub->text = $input;
        echo "✅ Обновлено.\n";
    }

    private function shift($offset, $all, $indices) {
        // Упрощённо
        echo "Сдвиг на {$offset} секунд (реализован в других языках).\n";
    }

    private function add($start, $end, $text) {
        $idx = count($this->subtitles) + 1;
        $this->subtitles[] = new Subtitle($idx, $start, $end, $text);
        echo "✅ Субтитр #{$idx} добавлен.\n";
    }

    private function delete($idx) {
        if ($idx < 1 || $idx > count($this->subtitles)) {
            echo "Неверный номер.\n";
            return;
        }
        array_splice($this->subtitles, $idx-1, 1);
        echo "✅ Субтитр удалён.\n";
    }

    public function run() {
        echo "🎬 Subtitle Editor (PHP) — загружено " . count($this->subtitles) . " субтитров.\n";
        while (true) {
            echo "\nМеню:\n";
            echo "1. Показать все субтитры\n";
            echo "2. Предпросмотр (первые 5)\n";
            echo "3. Редактировать субтитр\n";
            echo "4. Сдвиг времени\n";
            echo "5. Добавить субтитр\n";
            echo "6. Удалить субтитр\n";
            echo "7. Сохранить\n";
            echo "8. Выход\n";
            echo "Выберите действие: ";
            $choice = trim(fgets(STDIN));

            switch ($choice) {
                case '1': $this->listAll(); break;
                case '2': $this->preview(); break;
                case '3':
                    echo "Номер субтитра: ";
                    $idx = (int) trim(fgets(STDIN));
                    $this->edit($idx);
                    break;
                case '4':
                    echo "Сдвиг в секундах: ";
                    $offset = (float) trim(fgets(STDIN));
                    echo "Применить ко всем? (y/n): ";
                    $all = trim(fgets(STDIN)) == 'y';
                    $indices = [];
                    if (!$all) {
                        echo "Номера через запятую: ";
                        $input = trim(fgets(STDIN));
                        $indices = array_map('intval', explode(',', $input));
                    }
                    $this->shift($offset, $all, $indices);
                    break;
                case '5':
                    echo "Начало (hh:mm:ss,mmm): ";
                    $start = trim(fgets(STDIN));
                    echo "Конец (hh:mm:ss,mmm): ";
                    $end = trim(fgets(STDIN));
                    echo "Текст: ";
                    $text = trim(fgets(STDIN));
                    $this->add($start, $end, $text);
                    break;
                case '6':
                    echo "Номер для удаления: ";
                    $idx = (int) trim(fgets(STDIN));
                    $this->delete($idx);
                    break;
                case '7':
                    echo "Имя файла для сохранения (Enter для перезаписи): ";
                    $name = trim(fgets(STDIN));
                    if (empty($name)) $name = null;
                    $this->save($name);
                    break;
                case '8':
                    echo "Сохранить перед выходом? (y/n): ";
                    if (trim(fgets(STDIN)) == 'y') {
                        $this->save();
                    }
                    return;
                default:
                    echo "Неверный выбор.\n";
            }
        }
    }
}

$filename = $argv[1] ?? 'subtitles.srt';
$editor = new SubtitleEditor($filename);
$editor->run();
?>
