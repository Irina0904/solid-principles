package repository

import (
	"database/sql"
	"example/solid/internal/repository/model"
)

type RepositoryWriter interface {
	CreateOrder(model.Order) error
}

type DBInitializer interface {
	GetDB() *sql.DB
	Close() error
}
