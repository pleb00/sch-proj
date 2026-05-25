package main

import (
	"fmt"
	"go-rest-api/routes"
	"os"
)

func main() {
	r := routes.SetupRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	r.Run(fmt.Sprintf("0.0.0.0:%s", port))
}
