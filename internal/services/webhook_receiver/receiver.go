package webhookreceiver

import "context"

/*
Push event to the queue
*/
type WebhookReceiver interface {
	ReceiveEvent(ctx context.Context, event Event) error
}

type WebhookReceiverImpl struct{}

func WebhookReceiverService() WebhookReceiver {
	return &WebhookReceiverImpl{}
}

func (r *WebhookReceiverImpl) ReceiveEvent(ctx context.Context, event Event) error {
	return nil
}
