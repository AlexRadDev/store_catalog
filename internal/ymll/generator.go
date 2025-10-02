package ymll

import (
	"fmt"
	"log"
	"strings"
	"time"

	"testCatalog/internal/model"
)

// GenerateYML генерирует YML-файл
func GenerateYML(categories []model.Category, products []model.Product) string {

	log.Printf("Начало генерации YML для %d категорий и %d товаров", len(categories), len(products))

	var sb strings.Builder
	sb.WriteString(`<?xml version="1.0" encoding="UTF-8"?>` + "\n")
	sb.WriteString(fmt.Sprintf("<yml_catalog date=\"%s\">\n", time.Now().Format("2006-01-02 15:04")))
	sb.WriteString("  <shop>\n")
	sb.WriteString("    <categories>\n")

	for _, c := range categories {
		if c.ParentCategory.ID > 0 {
			sb.WriteString(fmt.Sprintf("      <category id=\"%d\" parentId=\"%d\">%s</category>\n", c.ID, c.ParentCategory.ID, escapeXML(c.Name)))
		} else {
			sb.WriteString(fmt.Sprintf("      <category id=\"%d\">%s</category>\n", c.ID, escapeXML(c.Name)))
		}
	}

	sb.WriteString("    </categories>\n")
	sb.WriteString("    <offers>\n")

	for _, p := range products {
		sb.WriteString(fmt.Sprintf("      <offer id=\"%d\">\n", p.ID))
		sb.WriteString(fmt.Sprintf("        <name>%s</name>\n", escapeXML(p.Name)))
		sb.WriteString(fmt.Sprintf("        <price>%.2f</price>\n", p.Price))
		if p.OldPrice > 0 {
			sb.WriteString(fmt.Sprintf("        <oldprice>%.2f</oldprice>\n", p.OldPrice))
		}
		sb.WriteString(fmt.Sprintf("        <categoryId>%d</categoryId>\n", p.CategoryID))
		if p.Picture != "" {
			sb.WriteString(fmt.Sprintf("        <picture>%s</picture>\n", escapeXML(p.Picture)))
		}
		if p.Barcode != "" {
			sb.WriteString(fmt.Sprintf("        <barcode>%s</barcode>\n", escapeXML(p.Barcode)))
		}
		sb.WriteString("      </offer>\n")
	}

	sb.WriteString("    </offers>\n")
	sb.WriteString("  </shop>\n")
	sb.WriteString("</yml_catalog>\n")

	log.Printf("YML успешно сгенерирован, длина: %d байт", sb.Len())
	
	return sb.String()
}

// escapeXML экранирует специальные символы для XML
func escapeXML(s string) string {
	replacer := strings.NewReplacer(
		"&", "&amp;",
		"<", "&lt;",
		">", "&gt;",
		"\"", "&quot;",
		"'", "&apos;",
	)
	return replacer.Replace(s)
}
