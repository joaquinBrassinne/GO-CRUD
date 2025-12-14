package main

import (
	"crud/internal/service"
	"crud/internal/store"
	"crud/internal/transport"
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "modernc.org/sqlite"
)

func main() {
	db, err := sql.Open("sqlite", "./products.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	q := `CREATE TABLE IF NOT EXISTS products (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		price REAL NOT NULL
	);`

	_, err = db.Exec(q)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Tabla creada con exito")

	ProductStore := store.New(db)
	ProductService := service.New(ProductStore)
	ProductHanlder := transport.New(ProductService)

	http.HandleFunc("/products", ProductHanlder.ProductHandler)
	http.HandleFunc("/products/", ProductHanlder.ProductByIDHandler)

	fmt.Println("Servidor ejectuandose en http://localhost:8080")
	fmt.Println("API Endpoints:")
	fmt.Println("GET    /products    -> Listar todos los productos")
	fmt.Println("POST   /products    -> Crear un nuevo producto")
	fmt.Println("GET   /products/{id}  -> Obtener un producto por ID")
	fmt.Println("PUT   /products/{id}  -> Actualizar un producto por ID")
	fmt.Println("DELETE /products/{id}  -> Eliminar un producto por ID")

	log.Fatal(http.ListenAndServe(":8080", nil))

}
