package main

import (
	"log"

	"proglog/LetsGo/server"
)

func main() {
	srv := server.NewHttpServer(":8080")
	log.Fatal(srv.ListenAndServe())
}
