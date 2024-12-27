package api

import (
	"context"
	"webhooker/internal/services/models"
)

//go:generate mockgen -source=api.go -destination=mocks/api_mock.go
type OrderStorage interface {
	GetOrder(string) (*models.Order, error)
	GetOrders(*models.OrderFilter) ([]*models.Order, error)
	SaveOrder(*models.Order) error
	UpdateOrder(*models.Order) error
}

type EventStorage interface {
	SaveEvent(*models.Event) error
	UpdateEvent(*models.Event) error
	GetEvents(*models.EventsFilter) ([]*models.Event, error)
}

// transaction based on https://blog.stackademic.com/design-repository-registry-and-seamless-transactions-at-the-service-level-3d47d2630a19
type StorageRegistry interface {
	OrderStorage() OrderStorage
	EventStorage() EventStorage
	Transaction(context.Context, func(StorageRegistry) error) error
}
