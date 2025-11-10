package repository

import (
	"context"
	"database/sql"
	"errors"

	"github.com/Vadim-Makhnev/orders-service/db"
	"github.com/Vadim-Makhnev/orders-service/internal/model"
)

type OrderRepository struct{}

func (r *OrderRepository) Save(order *model.Order) error {
	query := `
	INSERT INTO orders (id, user_id, amount, status)
	VALUES ($1, $2,$3, $4)
	ON CONFLICT (id) DO NOTHING`
	_, err := db.DB.ExecContext(context.Background(), query,
		order.ID, order.UserID, order.Amount, order.Status)

	return err
}

func (r *OrderRepository) FindByID(id string) (*model.Order, error) {
	var order model.Order
	query := `SELECT id, user_id, amount, status, created FROM orders WHERE id = $1`
	err := db.DB.QueryRowContext(context.Background(), query, id).Scan(
		&order.ID, &order.UserID, &order.Amount, &order.Status, &order.Created)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &order, nil
}
