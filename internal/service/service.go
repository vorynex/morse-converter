package service

import (
    "strings"

    "github.com/Yandex-Practicum/morse-converter/pkg/morse"
)

func Process(data string) (string, error) {
    // Удаляем пробелы и переносы строк для проверки
    trimmed := strings.TrimSpace(data)
    if trimmed == "" {
        return "", nil
    }

    // Проверяем, является ли строка кодом Морзе
    isMorse := true
    for _, ch := range trimmed {
        // Разрешенные символы для кода Морзе
        if ch != '.' && ch != '-' && ch != ' ' && ch != '\n' && ch != '\r' && ch != '\t' {
            isMorse = false
            break
        }
    }

    // Если это код Морзе → конвертируем в текст
    if isMorse {
        result := morse.ToText(trimmed)
        return result, nil
    }

    // Если это текст → конвертируем в код Морзе
    result := morse.ToMorse(trimmed)
    return result, nil
}