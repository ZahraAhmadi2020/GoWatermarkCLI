package main

import (
    "flag"
    "fmt"
    "log"
    "os"
    "path/filepath"
)

func main() {
    // Определяем аргументы командной строки
    inputDir := flag.String("input", "", "Path to the input directory")
    watermarkImage := flag.String("watermark", "", "Path to the watermark image")
    outputDir := flag.String("output", "", "Path to the output directory")
    flag.Parse()

    // Проверяем аргументы
    if *inputDir == "" || *watermarkImage == "" || *outputDir == "" {
        log.Fatal("Please provide input directory, watermark image, and output directory")
    }

    // Рекурсивная обработка изображений
    err := filepath.Walk(*inputDir, func(path string, info os.FileInfo, err error) error {
        if err != nil {
            return err
        }
        if !info.IsDir() {
            // Обрабатываем файл изображения
            go processImage(path, *watermarkImage, *outputDir)
        }
        return nil
    })

    if err != nil {
        log.Fatal(err)
    }

    // Ждем завершения всех горутин (можно улучшить с использованием WaitGroup)
    fmt.Println("Processing images...")
}
