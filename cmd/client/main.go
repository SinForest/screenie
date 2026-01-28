package main

import (
	"context"
	"log"

	"example.com/todo/screenie/internal/client"
	"example.com/todo/screenie/internal/helpers"
)

func main() {
	c := client.New(helpers.SocketPath("screenie"))
	res, err := c.Health(context.TODO())
	if err != nil {
		log.Fatalf("health check failed: %+v", err)
	}
	log.Printf("health check: %+v", res)
}
