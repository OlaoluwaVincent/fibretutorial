package main

import (
	"log"

	"github.com/olaoluwavincent/fibre-tutorial/internal/server"
)

func main() {
	application := server.NewServer()
	log.Fatal(application.App.Listen(":3000"))
}
