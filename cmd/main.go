package main

import (
	"log"
	"os"
	"path/filepath"

	"testCatalog/internal/api"
	"testCatalog/internal/model"
	"testCatalog/internal/ymll"
)

func main() {
	// Загружаем конфиг
	cfg, err := model.LoadConfig("config/config.json")
	if err != nil {
		log.Fatalf("Ошибка загрузки конфиг файла: %v", err)
	}
	log.Println("Конфиг файл успешно загружен")

	// Получаем данные
	log.Println("Начало получения категорий")
	categories := api.GetCategories(cfg)
	if categories == nil {
		log.Println("Предупреждение: получен пустой список категорий")
	}
	log.Printf("Успешно получено %d категорий", len(categories))

	log.Println("Начало получения товаров")
	products := api.GetProducts(cfg)
	if products == nil {
		log.Println("Предупреждение: получен пустой список товаров")
	}
	log.Printf("Успешно получено %d товаров", len(products))

	// Генерация YML
	log.Printf("Начало генерации YML для %d категорий и %d товаров", len(categories), len(products))
	ymlData := ymll.GenerateYML(categories, products)

	// Создаём директорию для выходного файла, если она не существует
	if err := os.MkdirAll(filepath.Dir(cfg.OutputPath), 0755); err != nil {
		log.Fatalf("Ошибка создания директории для YML: %v", err)
	}

	// Сохранение
	err = os.WriteFile(cfg.OutputPath, []byte(ymlData), 0644)
	if err != nil {
		log.Fatalf("Ошибка сохранения YML: %v", err)
	}
	
	log.Printf("YML успешно сохранен: %s\n", cfg.OutputPath)
}
