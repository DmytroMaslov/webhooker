package api

import (
	"context"
	"webhooker/internal/services/models"
)

//go:generate mockgen -source=api.go -destination=mocks/api_mock.go
type OrderStorage interface {
	GetOrder(context.Context, string) (*models.Order, error)
	GetOrders(context.Context, *models.OrderFilter) ([]*models.Order, error)
	SaveOrder(context.Context, *models.Order) error
	UpdateOrder(context.Context, *models.Order) error
}

type EventStorage interface {
	SaveEvent(context.Context, *models.Event) error
	UpdateEvent(context.Context, *models.Event) error
	GetEvents(context.Context, *models.EventsFilter) ([]*models.Event, error)
}

// transaction based on https://blog.stackademic.com/design-repository-registry-and-seamless-transactions-at-the-service-level-3d47d2630a19
type StorageRegistry interface {
	OrderStorage() OrderStorage
	EventStorage() EventStorage
	Transaction(context.Context, func(StorageRegistry) error) error
}
