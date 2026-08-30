package handlers

import (
    "fmt"
    "io"
    "net/http"
    "os"
    "path/filepath"
    "time"

    "github.com/Yandex-Practicum/morse-converter/internal/service"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodGet {
        http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
        return
    }

    data, err := os.ReadFile("index.html")
    if err != nil {
        http.Error(w, "Не удалось загрузить страницу", http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "text/html; charset=utf-8")
    w.Write(data)
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
    if r.Method != http.MethodPost {
        http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
        return
    }

    err := r.ParseMultipartForm(10 << 20)
    if err != nil {
        http.Error(w, "Ошибка парсинга формы", http.StatusInternalServerError)
        return
    }

    file, header, err := r.FormFile("myFile")
    if err != nil {
        http.Error(w, "Ошибка получения файла", http.StatusInternalServerError)
        return
    }
    defer file.Close()

    data, err := io.ReadAll(file)
    if err != nil {
        http.Error(w, "Ошибка чтения файла", http.StatusInternalServerError)
        return
    }

    result, err := service.Process(string(data))
    if err != nil {
        http.Error(w, "Ошибка конвертации", http.StatusInternalServerError)
        return
    }

    timestamp := time.Now().UTC().Format("20060102_150405")
    
    ext := filepath.Ext(header.Filename)
    if ext == "" {
        ext = ".txt"
    }
    
    filename := fmt.Sprintf("converted_%s%s", timestamp, ext)

    err = os.WriteFile(filename, []byte(result), 0644)
    if err != nil {
        http.Error(w, "Ошибка сохранения файла", http.StatusInternalServerError)
        return
    }

    response := fmt.Sprintf(
        "✅ Конвертация выполнена успешно!\n\n"+
        "📁 Исходный файл: %s\n"+
        "📁 Результат сохранён в: %s\n\n"+
        "📝 Результат конвертации:\n%s",
        header.Filename, filename, result,
    )

    w.Header().Set("Content-Type", "text/plain; charset=utf-8")
    w.Write([]byte(response))
}