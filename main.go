package main

import (
	"book_management/route"
	"fmt"
	"log"
	"net/http"
)

func main() {

	r := router.SetupRouter()
	
	port := ":8080"
	fmt.Printf("Server running on http://localhost%s\n", port)
	fmt.Println("Available endpoints:")
	fmt.Println("  GET    /books")
	fmt.Println("  GET    /books/{id}")
	fmt.Println("  POST   /books")
	fmt.Println("  PUT    /books/{id}")
	fmt.Println("  DELETE /books/{id}")

	// Jalankan server
	log.Fatal(http.ListenAndServe(port, r))
}
