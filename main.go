package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

func main() {

	connStr := "postgres://postgres:Dxomark2020@localhost:5432/postgres?sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal("Ошибка подключения:", err)
	}
	defer db.Close()

	err = db.Ping()
	if err != nil {
		log.Fatal("База недоступна:", err)
	}

	rows, err := db.Query(`
		SELECT p.id, p.name, c.name, p.price
		FROM products p
		JOIN categories c ON p.category_id = c.id
	`)
	if err != nil {
		log.Fatal("Ошибка запроса:", err)
	}
	defer rows.Close()

	for rows.Next() {
		var id, price int
		var name, category string
		err := rows.Scan(&id, &name, &category, &price)
		if err != nil {
			log.Println("Ошибка чтения строки:", err)
			continue
		}
		fmt.Printf("%d | %s | %s | %d₸\n", id, name, category, price)
	}

}
