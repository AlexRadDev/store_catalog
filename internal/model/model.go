package model

import (
	"encoding/json"
	"errors"
	"os"
	"strings"
)

// Config содержит настройки приложения
type Config struct {
	APIUrl     string `json:"api_url"`
	APIToken   string `json:"api_token"`
	OutputPath string `json:"output_path"`
}

// Category представляет категорию из API
type Category struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	ParentCategory struct {
		ID int `json:"id"`
	} `json:"parentCategory"`
}

// Product представляет товар из API
type Product struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	CategoryID int     `json:"categoryId"`
	Price      float64 `json:"price"`
	OldPrice   float64 `json:"oldPrice"`
	Picture    string  `json:"picture"`
	Barcode    string  `json:"barcode"`
}

// LoadConfig загружает конфигурацию из JSON-файла
func LoadConfig(path string) (Config, error) {

	var cfg Config

	file, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}

	err = json.Unmarshal(file, &cfg)
	if err != nil {
		return cfg, err
	}

	// Валидация полей конфигурации
	if strings.TrimSpace(cfg.APIUrl) == "" {
		return cfg, errors.New("api_url не может быть пустым")
	}
	if strings.TrimSpace(cfg.APIToken) == "" {
		return cfg, errors.New("api_token не может быть пустым")
	}
	if strings.TrimSpace(cfg.OutputPath) == "" {
		return cfg, errors.New("output_path не может быть пустым")
	}

	return cfg, nil
}
