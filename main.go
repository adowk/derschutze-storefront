package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"
)

type Option struct {
	Name     string   `json:"name"`
	Position int      `json:"position"`
	Values   []string `json:"values"`
}

type Variant struct {
	ID             int64  `json:"id"`
	Option1        string `json:"option1"`
	Option2        string `json:"option2"`
	Option3        string `json:"option3"`
	Price          string `json:"price"`
	CompareAtPrice string `json:"compare_at_price"`
	Available      bool   `json:"available"`
}

type Product struct {
	ID          int64     `json:"id"`
	Title       string    `json:"title"`
	Handle      string    `json:"handle"`
	ProductType string    `json:"product_type"`
	BodyHTML    string    `json:"body_html"`
	Tags        []string  `json:"tags"`
	Options     []Option  `json:"options"`
	Variants    []Variant `json:"variants"`
	Images      []Image   `json:"images"`
	PublishedAt time.Time `json:"published_at"`
}

type Image struct {
	Src string `json:"src"`
}

type productsPage struct {
	Products []Product `json:"products"`
}

func main() {
	data, err := os.ReadFile("testdata/page1.json")
	if err != nil {
		log.Fatal(err)
	}
	var page productsPage
	err = json.Unmarshal(data, &page)
	if err != nil {
		log.Fatal(err)
	}
	if len(page.Products) == 0 {
		log.Fatal("No products")
	}
	fmt.Println("Length", len(page.Products))
	first := page.Products[0]
	fmt.Printf("First product option: %+v\n", first.Options)
	for _, v := range first.Variants {
		fmt.Println("Option1:", v.Option1)
		fmt.Println("Available:", v.Available)
	}
}
