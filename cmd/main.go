package main

import (
    "log"
    "os"

    "github.com/Yandex-Practicum/morse-converter/internal/server"
)

func main() {
    logger := log.New(os.Stdout, "SERVER: ", log.Ldate|log.Ltime|log.Lshortfile)

    srv := server.NewServer(logger)

    logger.Println("🚀 Сервер запущен на http://localhost:8080")
    logger.Println("Для остановки нажмите Ctrl+C")

    err := srv.Server.ListenAndServe()
    if err != nil {
        logger.Fatalf("❌ Ошибка запуска сервера: %v", err)
    }
}