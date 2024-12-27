package main

import (
	"log"
	"webhooker/config"

	"webhooker/cmd/app"
)

func main() {
	c, err := config.GetConfig()
	if err != nil {
		log.Fatalf("failed to get config, %s", err)
	}
	app := app.App{
		Config: c,
	}

	app.Run()
}
