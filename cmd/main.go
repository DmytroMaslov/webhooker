package main

import (
	"log"
	"runtime"
	"webhooker/config"

	"webhooker/cmd/app"
)

func main() {
	log.Printf("app get %d cores\n", runtime.NumCPU())
	runtime.GOMAXPROCS(runtime.NumCPU())
	c, err := config.GetConfig()
	if err != nil {
		log.Fatalf("failed to get config, %s", err)
	}
	app := app.App{
		Config: c,
	}

	app.Run()
}
