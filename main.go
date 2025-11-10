package main

import (
	"log"
	"net/http"

	"github.com/Vadim-Makhnev/orders-service/config"
	"github.com/Vadim-Makhnev/orders-service/db"
	"github.com/Vadim-Makhnev/orders-service/internal/handler"
	"github.com/Vadim-Makhnev/orders-service/internal/kafka"
	"github.com/Vadim-Makhnev/orders-service/internal/repository"
	"github.com/Vadim-Makhnev/orders-service/internal/service"
	"github.com/Vadim-Makhnev/orders-service/producer"
	"github.com/Vadim-Makhnev/quickenv"
	"github.com/gorilla/mux"
)

func main() {
	_ = quickenv.MustLoad(&quickenv.LoadOptions{Debug: true})

	cfg := config.Load()

	db.Connect(cfg.DBURL)
	defer db.DB.Close()

	repo := &repository.OrderRepository{}
	srv := service.NewOrderService(repo)
	kafkaProducer := producer.NewKafkaProducer(cfg.KafkaBroker, cfg.KafkaTopic)
	orderHandler := handler.NewOrderHandler(srv, kafkaProducer)

	consumer := kafka.NewKafkaConsumer(cfg.KafkaBroker, cfg.KafkaTopic, "orders-group", srv)
	go consumer.Start()
	defer consumer.Close()
	defer kafkaProducer.Close()

	r := mux.NewRouter()
	r.HandleFunc("/orders", orderHandler.CreateOrder).Methods("POST")
	r.HandleFunc("/orders/{id}", orderHandler.GetOrder).Methods("GET")
	r.HandleFunc("/health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	log.Printf("server started on the port :%s", cfg.HTTPPort)
	log.Fatal(http.ListenAndServe(":"+cfg.HTTPPort, r))
}
