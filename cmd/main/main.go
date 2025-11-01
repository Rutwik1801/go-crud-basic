package main

import (
	"fmt"
	"go-crud-basic/pkg/routes"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

// main entry point of the application
func main() {
	r := mux.NewRouter()
	routes.RegisterBookStoreRoutes(r)
	http.Handle("/", r)
	fmt.Println("Server started at port 8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
