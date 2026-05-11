package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gorilla/mux"
)

type Product struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
	Img   string `json:"img"`
}

var db *sql.DB

func main() {
	var err error
	dsn := "root:99912345Misha!@tcp(127.0.0.1:3306)/piszshop_db"
	db, err = sql.Open("mysql", dsn)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	r := mux.NewRouter()

	// 1. API для товарів (має бути ПЕРЕД роздачею файлів)
	r.HandleFunc("/api/product/{id}", getProduct).Methods("GET")

	// 2. АВТОМАТИЧНА РОЗДАЧА ВСІХ СТОРІНОК
	// Це дозволить відкривати localhost:8080/catalog.html, localhost:8080/cart.html тощо.
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static/")))

	fmt.Println("Сервер Piszshop працює на http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	params := mux.Vars(r)
	var p Product
	err := db.QueryRow("SELECT id, name, price, img FROM products WHERE id = ?", params["id"]).Scan(&p.ID, &p.Name, &p.Price, &p.Img)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(p)
}
