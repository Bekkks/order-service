package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/mux"
	"order-service/internal/cashe"
	"order-service/internal/db"
	"order-service/internal/handlers"
	"order-service/internal/kafka"
)

func main() {
	// Инициализация DB
	dbConn, err := db.Connect("postgres://user:password@localhost:5432/orders_db?sslmode=disable")
	if err != nil {
		log.Fatal(err)
	}
	defer dbConn.Close()

	// Инициализация кэша
	cache := cache.New()

	// Загрузка кэша из DB
	if err := db.LoadCache(dbConn, cache); err != nil {
		log.Printf("Failed to load cache: %v", err)
	}

	// Запуск Kafka consumer
	go kafka.Consume(dbConn, cache)

	// HTTP сервер
	r := mux.NewRouter()
	r.HandleFunc("/order/{order_uid}", handlers.GetOrder(dbConn, cache)).Methods("GET")
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./web")))

	srv := &http.Server{
		Addr:    ":8081",
		Handler: r,
	}

	// Graceful shutdown
	go func() {
		log.Println("Starting HTTP server on :8081")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Ожидание сигнала завершения
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	// Завершение работы
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}
	log.Println("Server stopped gracefully")
}
