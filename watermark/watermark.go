package main

import (
    "image"
    "image/draw"
    "image/jpeg"
    "image/png"
    "os"
)

func processImage(imagePath string, watermarkPath string, outputDir string) {
    // Загружаем изображение
    imgFile, err := os.Open(imagePath)
    if err != nil {
        log.Println("Error opening image:", err)
        return
    }
    defer imgFile.Close()

    img, _, err := image.Decode(imgFile)
    if err != nil {
        log.Println("Error decoding image:", err)
        return
    }

    // Загружаем водяной знак
    watermarkFile, err := os.Open(watermarkPath)
    if err != nil {
        log.Println("Error opening watermark:", err)
        return
    }
    defer watermarkFile.Close()

    watermark, _, err := image.Decode(watermarkFile)
    if err != nil {
        log.Println("Error decoding watermark:", err)
        return
    }

    // Накладываем водяной знак
    offset := image.Pt(10, 10) // Позиция водяного знака
    bounds := img.Bounds()
    dst := image.NewRGBA(bounds)

    draw.Draw(dst, bounds, img, image.Point{}, draw.Src)
    draw.Draw(dst, watermark.Bounds().Add(offset), watermark, image.Point{}, draw.Over)

    // Сохраняем обработанное изображение
    outputFilePath := filepath.Join(outputDir, filepath.Base(imagePath))
    outFile, err := os.Create(outputFilePath)
    if err != nil {
        log.Println("Error creating output file:", err)
        return
    }
    defer outFile.Close()

    // Сохраняем как PNG (или JPEG)
    png.Encode(outFile, dst) // можно заменить на jpeg.Encode если нужно
}
