package repository

import (
	"database/sql"
	"example/solid/internal/repository/model"
	"fmt"
)

type SQLRepo struct {
	db          *sql.DB
	Initializer DBInitializer
}

func NewSQLRepository(initializer DBInitializer) *SQLRepo {
	return &SQLRepo{Initializer: initializer}
}

func (r *SQLRepo) InitDB() {
	db := r.Initializer.GetDB()
	r.db = db
}
// Имплементируем интерфейс RepositoryWriter
func (r *SQLRepo) CreateOrder(order model.Order) error {

	// Только запросы к БД
	// Создание заказа в БД
	_, err := r.db.Exec(
		"INSERT INTO orders (customer, products, total, status) VALUES (?, ?, ?, ?)",
		order.Customer, fmt.Sprintf("%v", order.Products), order.Total, order.Status,
	)
	if err != nil {
		return err
	}

	return nil
}
