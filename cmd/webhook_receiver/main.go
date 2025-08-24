package webhookreceiver

import (
	logUtil "webhooker/internal/logger"
)

/*
This app receive webhook and put it to the queue
*/
var (
	logger = logUtil.LoggerWithPrefix("WebhookReceiverApp")
)

func main() {
	app := WebhookReceiverApp{}
	app.Run()
}

type WebhookReceiverApp struct {
}

func (w *WebhookReceiverApp) Run() {
	logger.Info("WebhookReceiverApp started")
	// create broker
	// create service
	// create WEB handler
	// listen and serve
	// graceful shutdown
}
