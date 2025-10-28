package main

import (
	"context"
	"splitbek/ent"
	"splitbek/internal/eventbus"
	"splitbek/internal/server"
	"splitbek/internal/user"
)

func main() {
	client, _ := ent.Open("postgres", "host=localhost port=5432 user=postgres password=postgres dbname=splitbek sslmode=disable")
	defer client.Close()
	client.Schema.Create(context.Background())

	bus := eventbus.New()

	userRepo := user.NewRepository(client)

	userService := user.NewService(userRepo, bus)

	userHandler := user.NewHandler(userService)

	server := server.NewServer()
	server.Run(":6000")
}
