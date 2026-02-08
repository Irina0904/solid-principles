package service

import (
	"example/solid/internal/repository"
	"example/solid/internal/repository/model"
	"example/solid/internal/notification"
)

type OrderService struct {
	Repo repository.RepositoryWriter
	Notifier notification.Notifier
}

func NewOrderService(repo repository.RepositoryWriter, notifier notification.Notifier) *OrderService {
    return &OrderService {
		Repo : repo,
		Notifier: notifier,
	}
}

func (os OrderService) ProcessOrder(order model.Order) error {
	err := os.Repo.CreateOrder(order)
	if err != nil {
		return err
	}
    os.Notifier.SendNotification(order.Customer)

	return nil
}