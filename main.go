package main

import (
	"image/color"
	"log"

	"github.com/Hameleon-Project/grid-service/gridder"
)

func main() {
	// 1. Настройка параметров изображения
	imageConfig := gridder.ImageConfig{
		Width:  600,
		Height: 600,
		Name:   "my_grid_result.png", // Имя файла, под которым сохранится результат
	}

	// 2. Настройка параметров сетки
	gridConfig := gridder.GridConfig{
		Rows:              10,
		Columns:           10,
		LineStrokeWidth:   2.0,
		BorderStrokeWidth: 4.0,
		LineColor:         color.RGBA{100, 100, 100, 255}, // Серые линии
		BorderColor:       color.Black,
		BackgroundColor:   color.White,
	}

	// 3. Создаем новый Gridder
	g, err := gridder.New(imageConfig, gridConfig)
	if err != nil {
		log.Fatalf("Ошибка при создании сетки: %v", err)
	}

	// 4. Закрашиваем ячейку (например, 2-я строка, 3-я колонка) в красный
	redColor := color.RGBA{255, 0, 0, 255}
	err = g.PaintCell(2, 3, redColor)
	if err != nil {
		log.Printf("Не удалось покрасить ячейку: %v", err)
	}

	// 5. Сохраняем результат
	err = g.SavePNG()
	if err != nil {
		log.Fatalf("Ошибка при сохранении PNG: %v", err)
	}

	log.Println("Готово! Проверь файл my_grid_result.png")
}
