package handler

import (
	"encoding/json"
	"net/http"

	"github.com/Vadim-Makhnev/orders-service/internal/model"
	"github.com/Vadim-Makhnev/orders-service/internal/service"
	"github.com/Vadim-Makhnev/orders-service/producer"
	"github.com/gorilla/mux"
)

type OrderHandler struct {
	service *service.OrderService
	kafka   *producer.KafkaProducer
}

func NewOrderHandler(service *service.OrderService, kafka *producer.KafkaProducer) *OrderHandler {
	return &OrderHandler{service: service, kafka: kafka}
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
	var order model.Order
	if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if order.ID == "" || order.UserID == "" || order.Amount <= 0 {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}

	if order.Status == "" {
		order.Status = "pending"
	}

	data, err := json.Marshal(order)
	if err != nil {
		http.Error(w, "failed to marshalig structure", http.StatusInternalServerError)
		return
	}
	err = h.kafka.SendOrder([]byte(order.ID), data)
	if err != nil {
		http.Error(w, "failed to send to Kafka", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{
		"status": "Order sent to Kafka",
		"id":     order.ID,
	})

}

func (h *OrderHandler) GetOrder(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	order, err := h.service.GetOrder(id)
	if err != nil {
		http.Error(w, "database error", http.StatusInternalServerError)
		return
	}
	if order == nil {
		http.Error(w, "order not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}
