package main

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

type Product struct {
	Name      string
	Price     float64
	Available bool
}

func createProductTable(db *sql.DB) {
	/* schema we want to create
	Product Table
	- ID
	- Name
	- Price
	- Available
	- Date created
	*/

	query := `CREATE TABLE IF NOT EXISTS product(
			id SERIAL PRIMARY KEY,
			name VARCHAR(100) NOT NULL,
			price NUMERIC(6,2) NOT NULL,
			available BOOLEAN,
			created timestamp DEFAULT NOW()
	)`

	_, err := db.Exec(query)
	if err != nil {
		log.Fatal(err)
	}

}

func insertProduct(db *sql.DB, product Product) int {
	query := `INSERT INTO product(name,price,available)
				VALUES ($1, $2, $3) RETURNING id`

	var pk int
	err := db.QueryRow(query, product.Name, product.Price, product.Available).Scan(&pk)

	if err != nil {
		log.Fatal(err)
	}
	return pk
}

func main() {
	connstr := "postgres://postgres:secret@localhost:5432/gopgtest?sslmode=disable"

	// device type: postgres, username: postgres, password: secret, port no:5432, database: gopgtest

	db, err := sql.Open("postgres", connstr)

	defer db.Close()

	if err != nil {
		log.Fatal(err)
	}

	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}

	// creating database tables in gopgtest
	createProductTable(db)

	// // product := Product{"Book", 15.55, true}
	// // pk := insertProduct(db, product)

	// //fmt.Printf("ID=%d\n", pk)

	// var name string
	// var available bool
	// var price float64

	// query := "SELECT name, available, price FROM product WHERE id = $1"
	// err = db.QueryRow(query, 111).Scan(&name, &available, &price)
	// if err != nil {
	// 	if err == sql.ErrNoRows {
	// 		log.Fatalf("No rows found for ID %d", 111)
	// 	}
	// 	log.Fatal(err)
	// }

	// fmt.Printf("Name: %s\n", name)
	// fmt.Printf("Available: %t\n", available)
	// fmt.Printf("Prices: %f\n", price)

	data := []Product{}

	rows, err := db.Query("SELECT name, available, price FROM product")
	if err != nil {
		log.Fatal(err)
	}

	defer rows.Close()

	var name string
	var available bool
	var price float64

	for rows.Next() {
		err := rows.Scan(&name, &available, &price)
		if err != nil {
			log.Fatal(err)
		}

		data = append(data, Product{name, price, available})
	}

	fmt.Println(data)
}
