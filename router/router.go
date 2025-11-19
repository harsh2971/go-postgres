package router

import (
	"go-postgres/middleware"

	"github.com/gorilla/mux"
)

func Router() *mux.Router {
	router := mux.NewRouter()
	router.HandleFunc("/api/stock/{id}", middleware.GetStockById).Methods("GET")
	router.HandleFunc("/api/stocks", middleware.GetStocks).Methods("GET")
	router.HandleFunc("/api/stock/create", middleware.CreateStock).Methods("POST")
	router.HandleFunc("/api/stock/{id}", middleware.UpdateStock).Methods("PUT")
	router.HandleFunc("/api/stock/{id}", middleware.DeleteStock).Methods("DELETE")
	return router

}
