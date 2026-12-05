package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
)

type Product struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Category    string `json:"category"`
	Price       int    `json:"price"`
	Image       string `json:"image"`
	Condition   string `json:"condition"`
	Period      string `json:"period"`
	Material    string `json:"material"`
	Color       string `json:"color"`
	Size        string `json:"size"`
	IsNew       bool   `json:"isNew"`
	IsUnique    bool   `json:"isUnique"`
	Description string `json:"description"`
}

const dataFile = "products.json"

func loadProducts() ([]Product, error) {
	file, err := os.ReadFile(dataFile)
	if err != nil {
		return []Product{}, nil
	}
	var products []Product
	err = json.Unmarshal(file, &products)
	return products, err
}

func saveProducts(products []Product) error {
	data, err := json.MarshalIndent(products, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(dataFile, data, 0644)
}

func handleProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		return
	}

	products, err := loadProducts()
	if err != nil {
		http.Error(w, "Ошибка чтения данных", http.StatusInternalServerError)
		return
	}

	switch r.Method {
	case http.MethodGet:
		category := r.URL.Query().Get("category")
		if category != "" {
			var filtered []Product
			for _, p := range products {
				if p.Category == category {
					filtered = append(filtered, p)
				}
			}
			products = filtered
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(products)

	case http.MethodPost:
		var newProduct Product
		if err := json.NewDecoder(r.Body).Decode(&newProduct); err != nil {
			http.Error(w, "Неверный формат", http.StatusBadRequest)
			return
		}
		maxID := 0
		for _, p := range products {
			if p.ID > maxID {
				maxID = p.ID
			}
		}
		newProduct.ID = maxID + 1
		products = append(products, newProduct)
		if err := saveProducts(products); err != nil {
			http.Error(w, "Ошибка сохранения", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(newProduct)

	default:
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
	}
}

func handleDelete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "DELETE, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	if r.Method == http.MethodOptions {
		return
	}

	if r.Method != http.MethodDelete {
		http.Error(w, "Метод не разрешен", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	products, _ := loadProducts()
	var filtered []Product
	for _, p := range products {
		if p.ID != id {
			filtered = append(filtered, p)
		}
	}

	if err := saveProducts(filtered); err != nil {
		http.Error(w, "Ошибка сохранения", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func main() {
	http.HandleFunc("/api/products", handleProducts)
	http.HandleFunc("/api/products/delete", handleDelete)

	// Раздача статики
	fs := http.FileServer(http.Dir("../"))
	http.Handle("/", fs)

	fmt.Println("Сервер запущен на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}