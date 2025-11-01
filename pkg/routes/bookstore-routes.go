package routes

import (
	"go-crud-basic/pkg/controllers"

	"github.com/gorilla/mux"
)

// RegisterBookStoreRoutes registers all the routes for the bookstore application

var RegisterBookStoreRoutes = func(r *mux.Router) {

	r.HandleFunc("/book", controllers.GetBooks).Methods("GET")
	r.HandleFunc("/book/{bookId}", controllers.GetBook).Methods("GET")
	r.HandleFunc("/book", controllers.CreateBook).Methods("POST")
	r.HandleFunc("/book/{bookId}", controllers.UpdateBook).Methods("PUT")
	r.HandleFunc("/book/{bookId}", controllers.DeleteBook).Methods("DELETE")

}
