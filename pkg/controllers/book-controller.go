package controllers

import (
	"encoding/json"
	"go-crud-basic/pkg/models"
	"go-crud-basic/pkg/utils"
	"net/http"

	"github.com/gorilla/mux"
)

// this file has all the controller functions related to book resource

var NewBook models.Book

func GetBooks(w http.ResponseWriter, r *http.Request) {
	newBooks := models.GetAllBooks()
	res, _ := json.Marshal(newBooks)
	utils.SetHeader(w)
	w.WriteHeader(http.StatusOK)
	w.Write((res))
}

func GetBook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	bookId := vars["bookId"]
	ID := utils.StrToInt64(bookId)
	newBook, _ := models.GetBookById(ID)
	res, _ := json.Marshal(newBook)
	utils.SetHeader(w)
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func CreateBook(w http.ResponseWriter, r *http.Request) {
	CreateBook := &models.Book{}
	utils.ParseBody(r, CreateBook)
	book := CreateBook.CreateBook()
	res, _ := json.Marshal(book)
	utils.SetHeader(w)
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func DeleteBook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	bookId := vars["bookId"]
	ID := utils.StrToInt64(bookId)
	book := models.DeleteBook(ID)
	res, _ := json.Marshal(book)
	utils.SetHeader(w)
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}

func UpdateBook(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	var updateData = &models.Book{}
	utils.ParseBody(r, updateData)
	bookId := vars["bookId"]
	ID := utils.StrToInt64(bookId)

	// Get the existing book
	existingBook, db := models.GetBookById(ID)

	// Check if book exists
	if existingBook.ID == 0 {
		utils.SetHeader(w)
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"error": "Book not found"}`))
		return
	}

	// Update only non-empty fields
	if updateData.Name != "" {
		existingBook.Name = updateData.Name
	}
	if updateData.Author != "" {
		existingBook.Author = updateData.Author
	}
	if updateData.Publication != "" {
		existingBook.Publication = updateData.Publication
	}

	// Save the updated book
	db.Save(&existingBook)

	res, _ := json.Marshal(existingBook)
	utils.SetHeader(w)
	w.WriteHeader(http.StatusOK)
	w.Write(res)
}
