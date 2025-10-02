package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"testCatalog/internal/model"
)

// Запросы к API
const (
	queryCategories = `query FilterCategory { filterCategory { id name parentCategory { id } } }`
	queryProducts   = `query FilterProduct {
			filterProduct(filter: {statusId: 1}) {
				id
				name
				price
				oldPrice
				category { id }
				images { image }
				vendorCode
			}
		}`
)

// graphqlRequest отправляет GraphQL-запрос к API и возвращает ответ
func graphqlRequest(cfg model.Config, query string) ([]byte, error) {

	log.Printf("Отправка запроса к API: %s...", query[:min(len(query), 70)])

	payload := map[string]string{"query": query}

	body, err := json.Marshal(payload)
	if err != nil {
		return nil, fmt.Errorf("Ошибка маршалинга запроса: %v", err)
	}

	req, err := http.NewRequest("POST", cfg.APIUrl+"?token="+cfg.APIToken, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("ошибка создания запроса: %v", err)
	}

	req.Header.Set("Content-Type", "application/json")
	client := &http.Client{
		Timeout: 10 * time.Second, // .................................................  Устанавливаем таймаут 10 секунд
	}

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Ошибка выполнения запроса: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ошибка API, статус: %d", resp.StatusCode)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения ответа API: %v", err)
	}

	log.Println("Запрос к API успешно выполнен")

	return data, nil
}

// GetCategories получает список категорий из API.
func GetCategories(cfg model.Config) []model.Category {

	query := queryCategories

	data, err := graphqlRequest(cfg, query)
	if err != nil {
		log.Printf("Ошибка получения категорий: %v", err)
		return nil
	}

	var resp struct {
		Data struct {
			FilterCategory []model.Category `json:"filterCategory"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		log.Printf("Ошибка парсинга категорий: %v", err)
		return nil
	}

	log.Printf("Успешно получено %d категорий", len(resp.Data.FilterCategory))

	return resp.Data.FilterCategory
}

// GetProducts получает список товаров с фильтром statusId: 1 из API.
func GetProducts(cfg model.Config) []model.Product {
	
	query := queryProducts

	data, err := graphqlRequest(cfg, query)
	if err != nil {
		log.Printf("Ошибка получения товаров: %v", err)
		return nil
	}

	var resp struct {
		Data struct {
			FilterProduct []struct {
				ID       int     `json:"id"`
				Name     string  `json:"name"`
				Price    float64 `json:"price"`
				OldPrice float64 `json:"oldPrice"`
				Category struct {
					ID int `json:"id"`
				} `json:"category"`
				Images []struct {
					Image string `json:"image"`
				} `json:"images"`
				VendorCode string `json:"vendorCode"`
			} `json:"filterProduct"`
		} `json:"data"`
	}
	if err := json.Unmarshal(data, &resp); err != nil {
		log.Printf("Ошибка парсинга товаров: %v", err)
		return nil
	}

	var products []model.Product

	for _, p := range resp.Data.FilterProduct {
		img := ""
		if len(p.Images) > 0 {
			img = p.Images[0].Image
		} else {
			log.Printf("Товар ID %d не имеет изображений", p.ID)
		}
		products = append(products, model.Product{
			ID:         p.ID,
			Name:       p.Name,
			CategoryID: p.Category.ID,
			Price:      p.Price,
			OldPrice:   p.OldPrice,
			Picture:    img,
			Barcode:    p.VendorCode,
		})
	}

	log.Printf("Успешно получено %d товаров", len(products))

	return products
}

// min возвращает минимум из двух чисел.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
