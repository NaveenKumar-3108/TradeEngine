package routes

import (
	"TradeEngine/handlers"

	"github.com/gorilla/mux"
)

func SetupRoutes() *mux.Router {
	r := mux.NewRouter()

	r.HandleFunc("/api/pairs", handlers.AddCurrPairs).Methods("POST")
	r.HandleFunc("/api/orders", handlers.PlaceOrder).Methods("POST")
	r.HandleFunc("/api/orderbook", handlers.GetOrderDepth).Methods("GET")
	r.HandleFunc("/api/orders", handlers.GetUserOrders).Methods("GET")

	return r
}
