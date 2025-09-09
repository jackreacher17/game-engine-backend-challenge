package main

import (
	"game-engine/internal/api"
	"game-engine/internal/engine"
)

func main() {
	eng := engine.NewEngine(1000)

	go eng.Run()

	srv := api.NewServer(eng)

	// start server on :8080
	srv.Run(":8080")
}
