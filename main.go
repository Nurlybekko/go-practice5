package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	// подключение к PostgreSQL (замени пароль и имя БД под себя)
	connStr := "postgres://postgres:Dxomark2020@localhost:5432/postgres?sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	r := gin.Default()

	r.GET("/products", func(c *gin.Context) {
		start := time.Now()

		category := c.Query("category")
		minPrice := c.Query("min_price")
		maxPrice := c.Query("max_price")
		sort := c.Query("sort")
		limit := c.Query("limit")
		offset := c.Query("offset")

		query := `
			SELECT p.id, p.name, c.name, p.price
			FROM products p
			JOIN categories c ON p.category_id = c.id
			WHERE 1=1
		`

		args := []interface{}{}
		argNum := 1

		if category != "" {
			query += fmt.Sprintf(" AND c.name = $%d", argNum)
			args = append(args, category)
			argNum++
		}
		if minPrice != "" {
			query += fmt.Sprintf(" AND p.price >= $%d", argNum)
			args = append(args, minPrice)
			argNum++
		}
		if maxPrice != "" {
			query += fmt.Sprintf(" AND p.price <= $%d", argNum)
			args = append(args, maxPrice)
			argNum++
		}

		if sort == "price_asc" {
			query += " ORDER BY p.price ASC"
		} else if sort == "price_desc" {
			query += " ORDER BY p.price DESC"
		}

		if limit != "" {
			query += fmt.Sprintf(" LIMIT %s", limit)
		}
		if offset != "" {
			query += fmt.Sprintf(" OFFSET %s", offset)
		}

		rows, err := db.Query(query, args...)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		defer rows.Close()

		type Product struct {
			ID       int    `json:"id"`
			Name     string `json:"name"`
			Category string `json:"category"`
			Price    int    `json:"price"`
		}

		var list []Product
		for rows.Next() {
			var p Product
			rows.Scan(&p.ID, &p.Name, &p.Category, &p.Price)
			list = append(list, p)
		}

		c.Header("X-Query-Time", fmt.Sprintf("%v", time.Since(start)))
		c.JSON(http.StatusOK, list)
	})

	r.Run(":8080")
}
