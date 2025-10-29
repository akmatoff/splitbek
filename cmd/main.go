package main

import (
	"context"
	"fmt"
	"os"
	"splitbek/ent"
	"splitbek/internal/server"

	_ "github.com/lib/pq"
)

func main() {
	db_config := map[string]string{
		"host":     os.Getenv("DATABASE_HOST"),
		"port":     os.Getenv("DATABASE_PORT"),
		"user":     os.Getenv("DATABASE_USER"),
		"password": os.Getenv("DATABASE_PASSWORD"),
		"name":     os.Getenv("DATABASE_NAME"),
	}
	client, err := ent.Open("postgres", fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s", db_config["host"], db_config["port"], db_config["user"], db_config["password"], db_config["name"]))

	if err != nil {
		panic(err)
		fmt.Println("Failed to connect to database: ", err)
	}

	// Run the auto migration tool.
	if err := client.Schema.Create(context.Background()); err != nil {
		panic(err)
	}

	defer client.Close()

	// bus := eventbus.New()

	// userRepo := user.NewRepository(client)

	// userService := user.NewService(userRepo, bus)

	// userHandler := user.NewHandler(userService)

	server := server.NewServer()
	server.Run(":6000")
}
