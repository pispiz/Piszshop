package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

// Product описує структуру твоєї футболки
type Product struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
	Img   string `json:"img"`
}

var db *sql.DB

func main() {
	var err error

	// 1. Отримуємо адресу бази даних із системних змінних Railway
	// Якщо ми запускаємо код вдома (де немає змінної DATABASE_URL),
	// використовується твоя локальна адреса.
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		// Твоя локальна база для тестування вдома
		dsn = "root:99912345Misha!@tcp(127.0.0.1:3306)/piszshop_db"
	}

	// 2. Отримуємо порт, на якому має працювати сайт
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080" // Локальний порт
	}

	// Відкриваємо підключення до бази
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatalf("Помилка підключення до бази: %v", err)
	}
	defer db.Close()

	// Перевіряємо зв'язок
	err = db.Ping()
	if err != nil {
		log.Printf("Попередження: база недоступна, але сервер запускається: %v", err)
	}

	r := mux.NewRouter()

	// Налаштування маршрутів (API)
	r.HandleFunc("/api/product/{id}", getProduct).Methods("GET")

	// Роздача статичних файлів (твої HTML, CSS, images мають бути в папці static)
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static/")))

	fmt.Printf("Сервер Piszshop успішно запущений на порті %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, r))
}

// getProduct шукає товар у базі даних за ID
func getProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)

	var p Product
	// Запит до таблиці products, яку ти вже створив у Railway
	err := db.QueryRow("SELECT id, name, price, img FROM products WHERE id = ?", params["id"]).
		Scan(&p.ID, &p.Name, &p.Price, &p.Img)

	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		json.NewEncoder(w).Encode(map[string]string{"error": "Товар не знайдено"})
		return
	}

	json.NewEncoder(w).Encode(p)
}
