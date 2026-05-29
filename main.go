package main

import (
	"log"
	"net/http"

	config "github.com/notshtrikhcode/ordering-microservice/configs"
	"github.com/notshtrikhcode/ordering-microservice/handlers"
)

func main() {
	cfg := config.Load()
	handler := handlers.NewOrderHandler(cfg)

	http.HandleFunc("/order", handler.HandleOrder)
	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(`{"status":"ok"}`))
	})

	log.Println("🚀 Order Microservice started on :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
