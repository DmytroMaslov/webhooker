package services

import (
	"context"
	"fmt"
	logUtil "webhooker/internal/logger"
	"webhooker/internal/queue/inmemory"
	"webhooker/internal/schedule/delay"
	"webhooker/internal/services/models"
	"webhooker/internal/storage/api"

	otelUtil "webhooker/internal/otel"
)

var logger = logUtil.LoggerWithPrefix("webhook_service")

type WebhookService struct {
	storageRegistry api.StorageRegistry
	broker          *inmemory.Broker
	delay           *delay.Delay
}

func NewWebhookService(broker *inmemory.Broker, delay *delay.Delay, storageRegistry api.StorageRegistry) *WebhookService {
	return &WebhookService{
		broker:          broker,
		delay:           delay,
		storageRegistry: storageRegistry,
	}
}

func (s *WebhookService) SaveEvent(ctx context.Context, event *models.Event) error {
	if _, ok := models.StatusPriority[event.OrderStatus]; !ok {
		return fmt.Errorf("unsupported status")
	}

	// get event by id
	// if already exist: models.ErrAlreadyExist

	order, err := s.storageRegistry.OrderStorage().GetOrder(ctx, event.OrderID)
	if err != nil {
		return err
	}

	// here retrieve only event status, put them in map
	events, err := s.storageRegistry.EventStorage().GetEvents(ctx, &models.EventsFilter{OrderID: &event.OrderID})
	if err != nil {
		return err
	}

	for _, e := range events {
		if e.EventID == event.EventID {
			return models.ErrAlreadyExist
		}
	}

	if event.OrderStatus == models.PendingStatus || event.OrderStatus == models.ConfirmedStatus {
		// search event in db not in memory
		// select OrderStatus from Events where OrderID = event.OrderID
		// if count > 0 return models.ErrAfterFinal
		// composite index on OrderID, OrderStatus
		doneEvent := searchEventByStatus(events, models.DoneStatus)
		if doneEvent != nil && event.UpdateAt.After(doneEvent.UpdateAt) {
			return models.ErrAfterFinal
		}

		refundEvent := searchEventByStatus(events, models.RefundStatus)
		if refundEvent != nil {
			return models.ErrAfterFinal
		}

		failedEvent := searchEventByStatus(events, models.FailedStatus)
		if failedEvent != nil {
			return models.ErrAfterFinal
		}
	}

	if event.OrderStatus == models.ReturnStatus || event.OrderStatus == models.FailedStatus {
		// add index order_id is_final
		// receive isFinal from db

		// check if order in final state
		if order.IsFinal {
			return models.ErrAfterFinal
		}

		// check if order already has done status
		doneEvent := searchEventByStatus(events, models.DoneStatus)
		if doneEvent != nil {
			return models.ErrAfterFinal
		}
		event.IsFinal = true
	}

	if event.OrderStatus == models.DoneStatus {
		s.processWithDelay(ctx, event)
	}

	if event.OrderStatus == models.RefundStatus {

		doneEvent := searchEventByStatus(events, models.DoneStatus)

		if doneEvent != nil && event.UpdateAt.Sub(doneEvent.UpdateAt) < models.CooldownTime {
			event.IsFinal = true

			s.delay.Cancel(event.OrderID)
		} else {
			return models.ErrAfterFinal
		}
	}

	// save event and order in db
	s.processTX(ctx, event, order)

	// publish message in queue
	s.broker.Publish(event.OrderID, event)
	return nil
}

func (s *WebhookService) processTX(ctx context.Context, event *models.Event, order *models.Order) error {
	return s.storageRegistry.Transaction(ctx, func(txRepo api.StorageRegistry) error {
		err := txRepo.EventStorage().SaveEvent(ctx, event)
		if err != nil {
			return fmt.Errorf("failed to process err %w", err)
		}

		// update order only if priority of new event higher than event in order
		// for example we can receive DoneStatus and after than PendingStatus

		if models.StatusPriority[event.OrderStatus] < models.StatusPriority[order.Status] {
			return nil
		}

		// save new order
		if order.ID == "" {
			err := txRepo.OrderStorage().SaveOrder(ctx, &models.Order{
				ID:       event.OrderID,
				UserID:   event.UserID,
				Status:   event.OrderStatus,
				IsFinal:  event.IsFinal,
				CreateAt: event.CreateAt,
				UpdateAt: event.UpdateAt,
			})
			if err != nil {
				return err
			}
		} else {
			// update existing one
			err := txRepo.OrderStorage().UpdateOrder(ctx, &models.Order{
				ID:       order.ID,
				UserID:   order.UserID,
				Status:   event.OrderStatus,
				IsFinal:  event.IsFinal,
				CreateAt: order.CreateAt,
				UpdateAt: event.UpdateAt,
			})
			if err != nil {
				return err
			}
		}
		return nil
	})
}

/*
	func (s *WebhookService) process(event *models.Event, order *models.Order) error {
		err := s.eventStorage.SaveEvent(event)
		if err != nil {
			return fmt.Errorf("failed to process err %w", err)
		}

		// update order only if priority of new event higher than event in order
		// for example we can receive DoneStatus and after than PendingStatus

		if models.StatusPriority[event.OrderStatus] < models.StatusPriority[order.Status] {
			return nil
		}

		// save new order
		if order.ID == "" {
			err := s.orderStorage.SaveOrder(&models.Order{
				ID:       event.OrderID,
				UserID:   event.UserID,
				Status:   event.OrderStatus,
				IsFinal:  event.IsFinal,
				CreateAt: event.CreateAt,
				UpdateAt: event.UpdateAt,
			})
			if err != nil {
				return err
			}
		} else {
			// update existing one
			err := s.orderStorage.UpdateOrder(&models.Order{
				ID:       order.ID,
				UserID:   order.UserID,
				Status:   event.OrderStatus,
				IsFinal:  event.IsFinal,
				CreateAt: order.CreateAt,
				UpdateAt: event.UpdateAt,
			})
			if err != nil {
				return err
			}
		}

		return nil
	}
*/
func (s *WebhookService) processWithDelay(ctx context.Context, event *models.Event) {
	e := *event // to avoid data race
	ctx, span := otelUtil.StartSpan(ctx, "processWithDelay")
	defer span.End()
	fn := func() {
		order, err := s.storageRegistry.OrderStorage().GetOrder(ctx, event.OrderID)
		if err != nil {
			logger.Error("failed to change order status after cooldown, orderID %s, err:%s", event.OrderID, err.Error())
			return
		}
		if order.IsFinal {
			return
		}
		// publish chinazes in final state
		event.IsFinal = true
		s.broker.Publish(event.OrderID, event)

		// update order in db
		order.IsFinal = true
		err = s.storageRegistry.OrderStorage().UpdateOrder(ctx, order)
		if err != nil {
			logger.Error("failed to update order after cooldown, orderID %s, err:%s", event.OrderID, err.Error())
		}

		// update chinazes to final state
		err = s.storageRegistry.EventStorage().UpdateEvent(ctx, event)
		if err != nil {
			logger.Error("failed to update event after cooldown, eventID %s, err:%s", event.EventID, err.Error())
		}
		logger.Info("change order_id: %s and event_id: %s to final", event.EventID, event.OrderID)
	}

	go s.delay.AddJobFn(e.OrderID, fn, models.CooldownTime)
}
